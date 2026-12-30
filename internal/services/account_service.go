package services

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/utils"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)
	phonePattern    = regexp.MustCompile(`^\+?[0-9]{8,15}$`)
)

// AccountService covers what a signed-in user manages about themselves.
type AccountService struct {
	users *repositories.UserRepository
	auth  *AuthService
}

func NewAccountService(users *repositories.UserRepository, auth *AuthService) *AccountService {
	return &AccountService{users, auth}
}

type ProfileInput struct {
	Name     string `json:"name"`
	Username string `json:"username"` // empty clears it
	Phone    string `json:"phone"`    // empty clears it
}

func (s *AccountService) UpdateProfile(user *models.User, in ProfileInput) (*models.User, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, invalid("Nama wajib diisi (maks. 100 karakter)")
	}
	fields := map[string]any{"name": name, "username": nil, "phone": nil}

	if username := strings.ToLower(strings.TrimSpace(in.Username)); username != "" {
		if !usernamePattern.MatchString(username) {
			return nil, invalid("Username 3–30 karakter: huruf, angka, titik, garis bawah")
		}
		fields["username"] = username
	}
	if phone := strings.NewReplacer(" ", "", "-", "").Replace(in.Phone); phone != "" {
		if !phonePattern.MatchString(phone) {
			return nil, invalid("Nomor telepon tidak valid")
		}
		fields["phone"] = phone
	}
	if err := s.users.Update(user.ID, fields); err != nil {
		if strings.Contains(err.Error(), "idx_users_username") {
			return nil, fail(http.StatusConflict, "Username sudah dipakai")
		}
		return nil, err
	}
	return s.users.FindByID(user.ID)
}

func (s *AccountService) SetAvatar(user *models.User, url *string) (*models.User, error) {
	if err := s.users.Update(user.ID, map[string]any{"avatar_url": url}); err != nil {
		return nil, err
	}
	return s.users.FindByID(user.ID)
}

// SetPassword changes or creates the password and signs out other devices.
func (s *AccountService) SetPassword(user *models.User, current, next string) (*models.AuthResponse, error) {
	if err := checkLock(user); err != nil {
		return nil, err
	}
	if user.Password != "" && !utils.CheckPasswordHash(current, user.Password) {
		if err := s.users.RecordFailure(user.ID, maxFailures, lockFor); err != nil {
			return nil, err
		}
		return nil, invalid("Kata sandi saat ini salah")
	}
	if err := checkPassword(next); err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(next)
	if err != nil {
		return nil, err
	}
	return s.bumpAndSignIn(user, map[string]any{"password": hash})
}

type TOTPSetup struct {
	Secret     string `json:"secret"`
	OTPAuthURL string `json:"otpauthUrl"`
}

// SetupTOTP stores a pending secret. 2FA stays off until EnableTOTP sees a valid code.
func (s *AccountService) SetupTOTP(user *models.User) (*TOTPSetup, error) {
	if user.TOTPEnabled {
		return nil, fail(http.StatusConflict, "Verifikasi dua langkah sudah aktif")
	}
	secret, err := utils.NewTOTPSecret()
	if err != nil {
		return nil, err
	}
	if err := s.users.Update(user.ID, map[string]any{"totp_secret": secret, "totp_last_step": 0}); err != nil {
		return nil, err
	}
	return &TOTPSetup{secret, utils.TOTPURL(secret, user.Email)}, nil
}

type TOTPEnabled struct {
	*models.AuthResponse
	RecoveryCodes []string `json:"recoveryCodes"`
}

func (s *AccountService) EnableTOTP(user *models.User, code string) (*TOTPEnabled, error) {
	if user.TOTPEnabled || user.TOTPSecret == nil {
		return nil, invalid("Mulai pengaturan authenticator terlebih dahulu")
	}
	if err := s.auth.CheckSecondFactor(user, code); err != nil {
		return nil, asBadRequest(err)
	}
	codes := make([]string, 8)
	hashes := make([]string, 8)
	for i := range codes {
		c, err := utils.RandomString(utils.Readable, 10)
		if err != nil {
			return nil, err
		}
		codes[i], hashes[i] = c[:5]+"-"+c[5:], utils.HashCode(c)
	}
	session, err := s.bumpAndSignIn(user, map[string]any{
		"totp_enabled": true, "recovery_codes": strings.Join(hashes, ","),
	})
	if err != nil {
		return nil, err
	}
	return &TOTPEnabled{session, codes}, nil
}

func (s *AccountService) DisableTOTP(user *models.User, code string) (*models.AuthResponse, error) {
	if !user.TOTPEnabled {
		return nil, invalid("Verifikasi dua langkah belum aktif")
	}
	if err := s.auth.CheckSecondFactor(user, code); err != nil {
		return nil, asBadRequest(err)
	}
	return s.bumpAndSignIn(user, map[string]any{"totp_enabled": false, "totp_secret": nil, "recovery_codes": nil})
}

// asBadRequest keeps a wrong code from looking like an expired session to a signed-in client.
func asBadRequest(err error) error {
	if e, ok := err.(*Error); ok && e.Status == http.StatusUnauthorized {
		return invalid(e.Message)
	}
	return err
}

func (s *AccountService) bumpAndSignIn(user *models.User, fields map[string]any) (*models.AuthResponse, error) {
	fields["token_version"] = user.TokenVersion + 1
	if err := s.users.Update(user.ID, fields); err != nil {
		return nil, err
	}
	fresh, err := s.users.FindByID(user.ID)
	if err != nil {
		return nil, err
	}
	return s.auth.Session(fresh)
}
