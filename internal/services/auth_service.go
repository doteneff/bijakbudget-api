package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/utils"
	"google.golang.org/api/idtoken"
	"gorm.io/gorm"
)

const (
	maxFailures = 5
	lockFor     = 15 * time.Minute
	otpTTL      = 10 * time.Minute
	otpCooldown = time.Minute
)

type AuthService struct{ users *repositories.UserRepository }

func NewAuthService(users *repositories.UserRepository) *AuthService { return &AuthService{users} }

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 100 {
		return "", invalid("Email tidak valid")
	}
	return email, nil
}

func checkPassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return invalid("Kata sandi harus 8–72 karakter")
	}
	return nil
}

// RequestRegisterCode emails the code that Register needs.
func (s *AuthService) RequestRegisterCode(email string) error {
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	if err := s.checkUnregistered(email); err != nil {
		return err
	}
	return s.sendEmailCode(email, utils.CodeForRegister)
}

// checkUnregistered refuses an address that has an account. Its owner can always get in with
// ResetPassword, even when someone else registered it before codes were required.
func (s *AuthService) checkUnregistered(email string) error {
	_, err := s.users.FindByEmail(email)
	if err == nil {
		return fail(http.StatusConflict, "Email sudah terdaftar. Silakan masuk, atau pakai Lupa kata sandi.")
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return err
}

// Register creates an account once the emailed code proves who owns the address. Nothing is stored
// before that, so an unfinished attempt never holds an address.
func (s *AuthService) Register(name, email, password, code string) (*models.AuthResponse, error) {
	if strings.TrimSpace(code) == "" {
		// Installed apps from before codes were required end up here.
		return nil, fail(http.StatusUpgradeRequired, "Perbarui aplikasi untuk mendaftar, atau daftar di bijakbudget.web.app.")
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return nil, invalid("Nama wajib diisi (maks. 100 karakter)")
	}
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if err := checkPassword(password); err != nil {
		return nil, err
	}
	if err := s.checkUnregistered(email); err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	// Last, so that a mistake in the other fields does not use up the code.
	if _, err := s.useEmailCode(email, code); err != nil {
		return nil, err
	}
	user := &models.User{Name: name, Email: email, Password: hash, Provider: "local", Role: "member", EmailVerified: true}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}
	return s.Session(user)
}

func (s *AuthService) Login(email, password string) (*models.AuthResponse, error) {
	wrong := fail(http.StatusUnauthorized, "Email atau kata sandi salah")
	user, err := s.users.FindByEmail(strings.TrimSpace(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, wrong
	} else if err != nil {
		return nil, err
	}
	if err := checkLock(user); err != nil {
		return nil, err
	}
	if user.Password == "" || !utils.CheckPasswordHash(password, user.Password) {
		if err := s.users.RecordFailure(user.ID, maxFailures, lockFor); err != nil {
			return nil, err
		}
		return nil, wrong
	}
	return s.challengeOrSession(user)
}

func (s *AuthService) LoginGoogle(ctx context.Context, token string) (*models.AuthResponse, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" {
		// An empty audience would make idtoken accept tokens issued to any application.
		return nil, fail(http.StatusServiceUnavailable, "Login Google belum dikonfigurasi di server")
	}
	payload, err := idtoken.Validate(ctx, token, clientID)
	if err != nil {
		log.Printf("google token rejected: %v", err)
		return nil, fail(http.StatusUnauthorized, "Token Google tidak valid")
	}
	email, _ := payload.Claims["email"].(string)
	verified, _ := payload.Claims["email_verified"].(bool)
	if email == "" || !verified {
		return nil, fail(http.StatusUnauthorized, "Email Google belum terverifikasi")
	}
	name, _ := payload.Claims["name"].(string)
	return s.loginExternal(email, name, "google", true)
}

// firebaseProviders maps Firebase's names to the ones stored on accounts.
var firebaseProviders = map[string]string{"yahoo.com": "yahoo", "google.com": "google"}

// LoginFirebase handles providers brokered by Firebase Authentication: Yahoo, and Google in browsers.
func (s *AuthService) LoginFirebase(ctx context.Context, token string) (*models.AuthResponse, error) {
	id, err := utils.VerifyFirebaseToken(ctx, token, os.Getenv("FIREBASE_PROJECT_ID"))
	if err != nil {
		log.Printf("firebase token rejected: %v", err)
		return nil, fail(http.StatusUnauthorized, "Token login tidak valid")
	}
	provider, ok := firebaseProviders[id.Provider]
	if !ok {
		return nil, fail(http.StatusUnauthorized, "Penyedia login tidak didukung")
	}
	return s.loginExternal(id.Email, id.Name, provider, id.EmailVerified)
}

// loginExternal signs in an identity asserted by a provider, creating the account if needed.
func (s *AuthService) loginExternal(email, name, provider string, verified bool) (*models.AuthResponse, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	user, err := s.users.FindByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if name == "" {
			name, _, _ = strings.Cut(email, "@")
		}
		user = &models.User{Name: name, Email: email, Provider: provider, Role: "member", EmailVerified: verified}
		if err := s.users.Create(user); err != nil {
			return nil, err
		}
		return s.Session(user)
	}
	if err != nil {
		return nil, err
	}
	if !verified && user.Provider != provider {
		return nil, fail(http.StatusConflict, "Email sudah terdaftar. Masuk dengan cara yang dipakai saat mendaftar.")
	}
	if verified {
		if err := s.claim(user); err != nil {
			return nil, err
		}
	}
	return s.challengeOrSession(user)
}

// claim runs when someone first proves they own the email of an account made before registering
// needed a code. A password already set stays, even though nothing proved who chose it.
func (s *AuthService) claim(user *models.User) error {
	if user.EmailVerified {
		return nil
	}
	user.EmailVerified = true
	return s.users.Update(user.ID, map[string]any{"email_verified": true})
}

// RequestEmailCode emails the code that ResetPassword needs.
func (s *AuthService) RequestEmailCode(email string) error {
	return s.sendEmailCode(email, utils.CodeForReset)
}

func (s *AuthService) sendEmailCode(email string, purpose utils.CodePurpose) error {
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	if prev, err := s.users.FindOTP(email); err == nil && time.Since(prev.SentAt) < otpCooldown {
		return fail(http.StatusTooManyRequests, "Tunggu 1 menit sebelum meminta kode baru")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	code, err := utils.RandomString("0123456789", 6)
	if err != nil {
		return err
	}
	if err := s.users.SaveOTP(&models.EmailOTP{
		Email: email, CodeHash: utils.HashCode(code), SentAt: time.Now(), ExpiresAt: time.Now().Add(otpTTL),
	}); err != nil {
		return err
	}
	if err := utils.SendCode(email, code, purpose); err != nil {
		log.Printf("sending email code: %v", err)
		if _, delErr := s.users.DeleteOTP(email); delErr != nil {
			log.Printf("discarding unsent code: %v", delErr)
		}
		return fail(http.StatusServiceUnavailable, "Email kode tidak bisa dikirim. Coba lagi nanti, atau lanjutkan dengan Google atau Yahoo.")
	}
	return nil
}

// ResetPassword replaces a forgotten password after an emailed code, and signs out every device.
// An account with an authenticator app still has to pass that step.
func (s *AuthService) ResetPassword(email, code, password string) (*models.AuthResponse, error) {
	// Checked first, so a password that is too short does not use up the code.
	if err := checkPassword(password); err != nil {
		return nil, err
	}
	email, err := s.useEmailCode(email, code)
	if err != nil {
		return nil, err
	}
	user, err := s.users.FindByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fail(http.StatusNotFound, "Email ini belum terdaftar. Buat akun dulu.")
	} else if err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user.Password, user.HasPassword, user.EmailVerified = hash, true, true
	user.TokenVersion++
	if err := s.users.Update(user.ID, map[string]any{
		"password": hash, "email_verified": true, "token_version": user.TokenVersion,
	}); err != nil {
		return nil, err
	}
	return s.challengeOrSession(user)
}

// useEmailCode spends a one-time code and returns the address it proves.
func (s *AuthService) useEmailCode(email, code string) (string, error) {
	wrong := fail(http.StatusUnauthorized, "Kode salah atau kedaluwarsa")
	email, err := normalizeEmail(email)
	if err != nil {
		return "", err
	}
	allowed, err := s.users.SpendOTPAttempt(email, maxFailures)
	if err != nil {
		return "", err
	}
	if !allowed {
		return "", wrong
	}
	otp, err := s.users.FindOTP(email)
	if err != nil {
		return "", wrong
	}
	if time.Now().After(otp.ExpiresAt) ||
		subtle.ConstantTimeCompare([]byte(otp.CodeHash), []byte(utils.HashCode(strings.TrimSpace(code)))) != 1 {
		return "", wrong
	}
	if used, err := s.users.DeleteOTP(email); err != nil {
		return "", err
	} else if !used {
		return "", wrong
	}
	return email, nil
}

// VerifyMFA completes a login for an account with an authenticator app.
func (s *AuthService) VerifyMFA(mfaToken, code string) (*models.AuthResponse, error) {
	expired := fail(http.StatusUnauthorized, "Sesi verifikasi berakhir. Silakan masuk lagi.")
	claims, err := utils.ParseToken(mfaToken, utils.PurposeMFA)
	if err != nil {
		return nil, expired
	}
	user, err := s.users.FindByID(claims.Subject)
	if err != nil || user.TokenVersion != claims.Version {
		return nil, expired
	}
	if err := s.CheckSecondFactor(user, code); err != nil {
		return nil, err
	}
	return s.Session(user)
}

// CheckSecondFactor accepts an authenticator code or an unused recovery code.
func (s *AuthService) CheckSecondFactor(user *models.User, code string) error {
	if err := checkLock(user); err != nil {
		return err
	}
	code = strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(code))

	if user.TOTPSecret != nil {
		if step, ok := utils.VerifyTOTP(*user.TOTPSecret, code, user.TOTPLastStep, time.Now()); ok {
			used, err := s.users.UseTOTPStep(user.ID, step)
			if err != nil {
				return err
			}
			if used {
				user.TOTPLastStep = step
				return nil
			}
		}
	}
	if user.TOTPEnabled && user.RecoveryCodes != nil {
		hashes := strings.Split(*user.RecoveryCodes, ",")
		for i, h := range hashes {
			if h != utils.HashCode(code) {
				continue
			}
			next := strings.Join(append(hashes[:i:i], hashes[i+1:]...), ",")
			used, err := s.users.ReplaceRecoveryCodes(user.ID, *user.RecoveryCodes, next)
			if err != nil {
				return err
			}
			if used {
				user.RecoveryCodes = &next
				return nil
			}
		}
	}
	if err := s.users.RecordFailure(user.ID, maxFailures, lockFor); err != nil {
		return err
	}
	return fail(http.StatusUnauthorized, "Kode salah")
}

func checkLock(user *models.User) error {
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return fail(http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi dalam 15 menit.")
	}
	return nil
}

func (s *AuthService) challengeOrSession(user *models.User) (*models.AuthResponse, error) {
	if !user.TOTPEnabled {
		return s.Session(user)
	}
	token, err := utils.GenerateToken(user.ID, utils.PurposeMFA, user.TokenVersion, utils.MFATTL)
	if err != nil {
		return nil, err
	}
	return &models.AuthResponse{MFARequired: true, MFAToken: token}, nil
}

// Session issues a login token and clears the failure counter.
func (s *AuthService) Session(user *models.User) (*models.AuthResponse, error) {
	if err := s.users.Update(user.ID, map[string]any{"failed_attempts": 0, "locked_until": nil}); err != nil {
		return nil, err
	}
	token, err := utils.GenerateToken(user.ID, utils.PurposeSession, user.TokenVersion, utils.SessionTTL)
	if err != nil {
		return nil, err
	}
	return &models.AuthResponse{Token: token, User: user}, nil
}
