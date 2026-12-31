package routes

import (
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRegisterNeedsEmailCode(t *testing.T) {
	router := testRouter(t)
	anon := client{t: t, router: router}
	email := fmt.Sprintf("r%d@example.com", time.Now().UnixNano())
	body := func(password, code string) obj {
		return obj{"name": "Tes", "email": email, "password": password, "code": code}
	}
	wrong := func(code string) string {
		if code == "000000" {
			return "000001"
		}
		return "000000"
	}

	// Installed apps from before this change send no code.
	anon.call("POST", "/auth/register", obj{"name": "Tes", "email": email, "password": "rahasia123"}, 426)
	anon.call("POST", "/auth/register", body("rahasia123", "123456"), 401) // none was sent

	// Someone who does not own the address starts registering it, and leaves nothing behind.
	anon.call("POST", "/auth/register/code", obj{"email": email}, 204)
	code := emailedCode(t, email)
	anon.call("POST", "/auth/register", body("sandi-penyusup", wrong(code)), 401)
	anon.call("POST", "/auth/login", obj{"email": email, "password": "sandi-penyusup"}, 401)
	anon.call("POST", "/auth/register/code", obj{"email": email}, 429)

	// A refused password does not use up the code, and the owner's own password is the one that counts.
	anon.call("POST", "/auth/register", body("pendek", code), 400)
	res := anon.call("POST", "/auth/register", body("rahasia123", code), 201).(obj)
	if res["token"] == nil || res["user"].(obj)["emailVerified"] != true {
		t.Fatalf("registered: %v", res)
	}
	anon.call("POST", "/auth/login", obj{"email": email, "password": "sandi-penyusup"}, 401)
	anon.call("POST", "/auth/login", obj{"email": email, "password": "rahasia123"}, 200)
	anon.call("POST", "/auth/register", body("rahasia123", code), 409)
}

func TestRegisterCodeStopsAfterFiveGuesses(t *testing.T) {
	anon := client{t: t, router: testRouter(t)}
	email := fmt.Sprintf("g%d@example.com", time.Now().UnixNano())
	anon.call("POST", "/auth/register/code", obj{"email": email}, 204)
	code := emailedCode(t, email)
	body := obj{"name": "Tes", "email": email, "password": "rahasia123", "code": "x"}
	for range 5 {
		anon.call("POST", "/auth/register", body, 401)
	}
	body["code"] = code
	anon.call("POST", "/auth/register", body, 401)
}

func TestRegisterWhenEmailCannotBeSent(t *testing.T) {
	anon := client{t: t, router: testRouter(t)}
	t.Setenv("OTP_DEV_LOG", "")
	email := fmt.Sprintf("s%d@example.com", time.Now().UnixNano())
	for range 2 { // trying again is not held back by the one-minute wait
		res := anon.call("POST", "/auth/register/code", obj{"email": email}, 503).(obj)
		if res["error"] != "Email kode tidak bisa dikirim. Coba lagi nanti, atau lanjutkan dengan Google atau Yahoo." {
			t.Fatalf("message: %v", res["error"])
		}
	}
}

// Accounts from before codes were required keep working, and the address's owner can take one over.
func TestUnverifiedAccountsFromBefore(t *testing.T) {
	anon := client{t: t, router: testRouter(t)}
	email := fmt.Sprintf("o%d@example.com", time.Now().UnixNano())
	anon.register(email)
	db, err := gorm.Open(postgres.Open(os.Getenv("TEST_DATABASE_URL")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE users SET email_verified = false WHERE email = ?", email).Error; err != nil {
		t.Fatal(err)
	}
	old := anon
	old.token = anon.call("POST", "/auth/login", obj{"email": email, "password": "rahasia123"}, 200).(obj)["token"].(string)
	old.call("GET", "/me", nil, 200)

	anon.call("POST", "/auth/register/code", obj{"email": email}, 409)
	anon.call("POST", "/auth/otp/request", obj{"email": email}, 204)
	res := anon.call("POST", "/auth/password/reset",
		obj{"email": email, "code": emailedCode(t, email), "password": "sandi-pemilik"}, 200).(obj)
	if res["user"].(obj)["emailVerified"] != true {
		t.Error("the reset did not verify the address")
	}
	old.call("GET", "/me", nil, 401)
	anon.call("POST", "/auth/login", obj{"email": email, "password": "rahasia123"}, 401)
}
