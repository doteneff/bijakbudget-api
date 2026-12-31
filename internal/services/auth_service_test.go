package services

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Like the API tests, this needs TEST_DATABASE_URL with the migrations applied.
func TestSocialLoginAndPasswords(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret-123")
	users := repositories.NewUserRepository(db)
	auth := NewAuthService(users)
	run := time.Now().UnixNano()

	for _, provider := range []string{"google", "yahoo"} {
		email := fmt.Sprintf("%s%d@example.com", provider, run)
		// Registered before a code was needed, so the address was never verified.
		hash, err := utils.HashPassword("rahasia123")
		if err != nil {
			t.Fatal(err)
		}
		registered := &models.User{Name: "Tes", Email: email, Password: hash, Provider: "local", Role: "member"}
		if err := users.Create(registered); err != nil {
			t.Fatal(err)
		}

		// A provider that cannot vouch for the address does not open someone's account.
		if _, err := auth.loginExternal(email, "Tes", provider, false); err == nil || err.(*Error).Status != http.StatusConflict {
			t.Fatalf("%s: unverified email accepted: %v", provider, err)
		}

		for range 2 {
			res, err := auth.loginExternal(email, "Tes", provider, true)
			if err != nil {
				t.Fatal(err)
			}
			if res.User.ID != registered.ID || !res.User.HasPassword || !res.User.EmailVerified {
				t.Fatalf("%s: got %+v", provider, res.User)
			}
		}
		if _, err := auth.Login(email, "rahasia123"); err != nil {
			t.Fatalf("%s: password no longer works: %v", provider, err)
		}
		stored, err := users.FindByEmail(email)
		if err != nil || stored.TokenVersion != registered.TokenVersion {
			t.Fatalf("%s: other devices were signed out: %v", provider, err)
		}
	}

	// An account made by a provider has no password until its owner creates one.
	res, err := auth.loginExternal(fmt.Sprintf("new%d@example.com", run), "Tes", "google", true)
	if err != nil || res.User.HasPassword {
		t.Fatalf("got %+v, %v", res, err)
	}
}
