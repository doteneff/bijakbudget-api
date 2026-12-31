package routes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type obj = map[string]any

type client struct {
	t      *testing.T
	router *gin.Engine
	token  string
}

// call performs a request, checks the status and decodes the JSON body.
func (c client) call(method, path string, body any, want int) any {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, reader)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, want)
}

func (c client) do(req *http.Request, want int) any {
	c.t.Helper()
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	if rec.Code != want {
		c.t.Fatalf("%s %s: got %d want %d: %s", req.Method, req.URL, rec.Code, want, rec.Body)
	}
	if rec.Body.Len() == 0 {
		return nil
	}
	var out any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		c.t.Fatalf("%s %s: bad JSON %s", req.Method, req.URL, rec.Body)
	}
	return out
}

func (c client) register(email string) client {
	c.t.Helper()
	res := c.call("POST", "/auth/register", obj{"name": "Tes", "email": email, "password": "rahasia123"}, 201).(obj)
	c.token = res["token"].(string)
	return c
}

func (c client) categoryID(scope string, income bool) string {
	c.t.Helper()
	for _, item := range c.call("GET", "/categories?scope="+scope, nil, 200).([]any) {
		if item.(obj)["isIncome"] == income {
			return item.(obj)["id"].(string)
		}
	}
	c.t.Fatal("no category")
	return ""
}

func codeFor(t *testing.T, secret string, offset int64) string {
	t.Helper()
	code, err := utils.TOTPCode(secret, time.Now().Unix()/30+offset)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// testRouter needs a database with the migrations applied:
//
//	TEST_DATABASE_URL="postgres://postgres:test@localhost:55439/bb?sslmode=disable" go test ./...
func testRouter(t *testing.T) *gin.Engine {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret-123")
	t.Setenv("UPLOAD_DIR", t.TempDir())
	t.Setenv("OTP_DEV_LOG", "true")
	t.Setenv("SMTP_HOST", "")
	t.Setenv("GOOGLE_CLIENT_ID", "")
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRouter(router, db)
	return router
}

func TestAPI(t *testing.T) {
	router := testRouter(t)
	anon := client{t: t, router: router}
	run := fmt.Sprint(time.Now().UnixNano())
	emailA, emailB := "a"+run+"@example.com", "b"+run+"@example.com"

	// Everything that holds data needs a session.
	for _, path := range []string{"/transactions", "/categories", "/assets", "/bills", "/summary", "/me", "/family"} {
		anon.call("GET", path, nil, 401)
	}
	anon.call("POST", "/auth/google", obj{"idToken": "x"}, 503)

	a := anon.register(emailA)
	b := anon.register(emailB)
	anon.call("POST", "/auth/register", obj{"name": "x", "email": emailA, "password": "rahasia123"}, 409)
	anon.call("POST", "/auth/login", obj{"email": emailA, "password": "salah-sekali"}, 401)

	// Budget, expenses, and the position as of a date.
	food := a.categoryID("personal", false)
	salary := a.categoryID("personal", true)
	a.call("PUT", "/budgets/2026-12", obj{"amount": 150_000_000}, 204)
	a.call("PUT", "/budgets/2026-12", obj{"amount": 200_000_000}, 204) // update, not duplicate
	add := func(c client, scope, category, kind, date string, amount float64) string {
		t.Helper()
		return c.call("POST", "/transactions?scope="+scope,
			obj{"amount": amount, "type": kind, "categoryId": category, "date": date}, 201).(obj)["id"].(string)
	}
	first := add(a, "personal", food, "expense", "2026-12-01", 100_000_000)
	add(a, "personal", food, "expense", "2026-12-05", 25_000)
	add(a, "personal", food, "expense", "2026-12-31", 5_000)
	add(a, "personal", food, "expense", "2026-11-30", 999)
	add(a, "personal", salary, "income", "2026-12-05", 7_000)
	a.call("POST", "/transactions", obj{"amount": 1, "type": "expense", "categoryId": salary, "date": "2026-12-05"}, 400)
	a.call("POST", "/transactions", obj{"amount": -1, "type": "expense", "categoryId": food, "date": "2026-12-05"}, 400)

	day := a.call("GET", "/summary?date=2026-12-05", nil, 200).(obj)
	for key, want := range map[string]float64{
		"budget": 200_000_000, "daySpent": 25_000, "dayIncome": 7_000, "spentToDate": 100_025_000,
		"leftAtDate": 99_975_000, "monthSpent": 100_030_000, "monthLeft": 99_970_000,
	} {
		if day[key] != want {
			t.Errorf("summary %s = %v, want %v", key, day[key], want)
		}
	}
	if got := len(day["transactions"].([]any)); got != 2 {
		t.Errorf("transactions on date = %d, want 2", got)
	}
	if got := a.call("GET", "/summary?date=2026-10-01", nil, 200).(obj)["budget"]; got != nil {
		t.Errorf("month without budget = %v, want null", got)
	}
	list := a.call("GET", "/transactions?from=2026-12-01&to=2026-12-31", nil, 200).([]any)
	if len(list) != 4 || list[0].(obj)["date"] != "2026-12-31" {
		t.Errorf("unexpected list: %v", list)
	}

	// Personal books are private.
	b.call("GET", "/transactions/"+first, nil, 404)
	b.call("DELETE", "/transactions/"+first, nil, 404)
	b.call("POST", "/transactions", obj{"amount": 1, "type": "expense", "categoryId": food, "date": "2026-12-05"}, 400)
	b.call("GET", "/transactions?scope=family", nil, 403)
	a.call("GET", "/transactions/not-a-uuid", nil, 404)

	// A deleted category stays on old entries, and they remain editable.
	a.call("DELETE", "/categories/"+food, nil, 204)
	a.call("PUT", "/transactions/"+first,
		obj{"amount": 100_000_000, "title": "Renovasi", "type": "expense", "categoryId": food, "date": "2026-12-01"}, 200)

	// Assets.
	asset := a.call("POST", "/assets", obj{"name": "Tabungan", "type": "bank", "value": 5_000_000}, 201).(obj)["id"].(string)
	a.call("PUT", "/assets/"+asset, obj{"name": "Tabungan", "type": "bank", "value": 6_000_000}, 200)
	b.call("DELETE", "/assets/"+asset, nil, 404)
	a.call("POST", "/assets", obj{"name": "x", "type": "nope", "value": 1}, 400)
	a.call("DELETE", "/assets/"+asset, nil, 204)

	// Family: shared book for members, gone the moment they are removed.
	family := a.call("POST", "/family", obj{"name": "Keluarga Tes"}, 201).(obj)["family"].(obj)
	b.call("POST", "/family/join", obj{"code": "WRONGCODE"}, 404)
	joined := b.call("POST", "/family/join", obj{"code": family["inviteCode"]}, 200).(obj)["family"].(obj)
	if len(joined["members"].([]any)) != 2 {
		t.Fatalf("members: %v", joined["members"])
	}
	shared := add(a, "family", a.categoryID("family", false), "expense", "2026-12-02", 40_000)
	if got := b.call("GET", "/summary?scope=family&date=2026-12-02", nil, 200).(obj)["daySpent"]; got != float64(40_000) {
		t.Errorf("family spending seen by member = %v", got)
	}
	if got := b.call("GET", "/summary?date=2026-12-02", nil, 200).(obj)["daySpent"]; got != float64(0) {
		t.Errorf("family entry leaked into personal book: %v", got)
	}
	meA := a.call("GET", "/me", nil, 200).(obj)
	meB := b.call("GET", "/me", nil, 200).(obj)
	b.call("DELETE", "/family/members/"+meA["id"].(string), nil, 403)
	a.call("DELETE", "/family/members/"+meB["id"].(string), nil, 200)
	b.call("GET", "/transactions/"+shared+"?scope=family", nil, 403)
	b.call("POST", "/family/join", obj{"code": family["inviteCode"]}, 404) // code was rotated

	// Profile.
	username := "u" + run[len(run)-10:]
	a.call("PUT", "/me", obj{"name": "Andi", "username": username, "phone": "+62 812-3456-7890"}, 200)
	b.call("PUT", "/me", obj{"name": "Budi", "username": username}, 409)
	b.call("PUT", "/me", obj{"name": "Budi", "phone": "abc"}, 400)

	send := func(as client, path, field string, content []byte, want int) any {
		t.Helper()
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		part, err := w.CreateFormFile(field, "photo.png")
		if err != nil {
			t.Fatal(err)
		}
		part.Write(content)
		w.Close()
		req := httptest.NewRequest("POST", "/api/v1"+path, &body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		return as.do(req, want)
	}
	upload := func(content []byte, want int) any {
		t.Helper()
		return send(a, "/me/avatar", "avatar", content, want)
	}
	upload([]byte("<html><script>alert(1)</script>"), 400)
	url := upload([]byte("\x89PNG\r\n\x1a\nrest"), 200).(obj)["avatarUrl"].(string)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
	if rec.Code != 200 {
		t.Errorf("avatar not served: %d", rec.Code)
	}

	// Receipts are private to the book, survive edits and go away with their transaction.
	png := []byte("\x89PNG\r\n\x1a\nreceipt")
	receiptEntry := obj{"amount": 25000, "type": "expense", "categoryId": a.categoryID("personal", false), "date": "2026-12-30"}
	path := "/transactions/" + a.call("POST", "/transactions", receiptEntry, 201).(obj)["id"].(string)
	photo := func(as client) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/api/v1"+path+"/receipt", nil)
		req.Header.Set("Authorization", "Bearer "+as.token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	a.call("GET", path+"/receipt", nil, 404)
	send(a, path+"/receipt", "receipt", []byte("not an image"), 400)
	send(b, path+"/receipt", "receipt", png, 404)
	send(a, path+"/receipt", "receipt", make([]byte, 6<<20), 400)
	firstKey := send(a, path+"/receipt", "receipt", png, 200).(obj)["receipt"].(string)
	if got := photo(a); got.Code != 200 || !bytes.Equal(got.Body.Bytes(), png) || got.Header().Get("Content-Type") != "image/png" {
		t.Errorf("receipt: %d %q", got.Code, got.Header().Get("Content-Type"))
	}
	if got := photo(b); got.Code != 404 {
		t.Errorf("stranger sees the receipt: %d", got.Code)
	}
	if got := photo(anon); got.Code != 401 {
		t.Errorf("receipt without a session: %d", got.Code)
	}
	stored := func(key string) bool {
		_, err := os.Stat(filepath.Join(os.Getenv("UPLOAD_DIR"), key))
		return err == nil
	}
	if a.call("PUT", path, receiptEntry, 200).(obj)["receipt"] != firstKey {
		t.Error("editing dropped the receipt")
	}
	second := send(a, path+"/receipt", "receipt", png, 200).(obj)["receipt"].(string)
	if stored(firstKey) || !stored(second) {
		t.Error("the replaced photo was kept, or the new one lost")
	}
	if a.call("DELETE", path+"/receipt", nil, 200).(obj)["receipt"] != nil || stored(second) {
		t.Error("receipt not removed")
	}
	third := send(a, path+"/receipt", "receipt", png, 200).(obj)["receipt"].(string)
	a.call("DELETE", path, nil, 204)
	if stored(third) {
		t.Error("photo outlived its transaction")
	}

	// Authenticator: enable, challenge at login, replay and recovery codes.
	setup := a.call("POST", "/me/2fa/setup", nil, 200).(obj)
	secret := setup["secret"].(string)
	a.call("POST", "/me/2fa/enable", obj{"code": "000000x"}, 400)
	enabled := a.call("POST", "/me/2fa/enable", obj{"code": codeFor(t, secret, -1)}, 200).(obj)
	a.call("GET", "/me", nil, 401) // old sessions are revoked
	a.token = enabled["token"].(string)
	recovery := enabled["recoveryCodes"].([]any)[0].(string)

	challenge := anon.call("POST", "/auth/login", obj{"email": emailA, "password": "rahasia123"}, 200).(obj)
	if challenge["token"] != nil || challenge["mfaRequired"] != true {
		t.Fatalf("2FA skipped: %v", challenge)
	}
	mfa := challenge["mfaToken"].(string)
	client{t: t, router: router, token: mfa}.call("GET", "/me", nil, 401)
	now := codeFor(t, secret, 0)
	anon.call("POST", "/auth/2fa/verify", obj{"mfaToken": mfa, "code": now}, 200)
	anon.call("POST", "/auth/2fa/verify", obj{"mfaToken": mfa, "code": now}, 401)
	anon.call("POST", "/auth/2fa/verify", obj{"mfaToken": mfa, "code": recovery}, 200)
	anon.call("POST", "/auth/2fa/verify", obj{"mfaToken": mfa, "code": recovery}, 401)
	for range 4 {
		anon.call("POST", "/auth/2fa/verify", obj{"mfaToken": mfa, "code": "111111x"}, 401)
	}
	anon.call("POST", "/auth/login", obj{"email": emailA, "password": "rahasia123"}, 429) // locked

	// Email code: proving ownership, as Google and Yahoo do, keeps the password and other sessions.
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	anon.call("POST", "/auth/otp/request", obj{"email": emailB}, 204)
	anon.call("POST", "/auth/otp/request", obj{"email": emailB}, 429)
	match := regexp.MustCompile(`login code for \S+: (\d{6})`).FindStringSubmatch(logs.String())
	if match == nil {
		t.Fatalf("no code logged: %s", logs.String())
	}
	anon.call("POST", "/auth/otp/verify", obj{"email": emailB, "code": "abc"}, 401)
	session := anon.call("POST", "/auth/otp/verify", obj{"email": emailB, "code": match[1]}, 200).(obj)
	anon.call("POST", "/auth/otp/verify", obj{"email": emailB, "code": match[1]}, 401)
	if account := session["user"].(obj); account["hasPassword"] != true || account["emailVerified"] != true {
		t.Fatalf("password lost or email not verified: %v", account)
	}
	b.call("GET", "/me", nil, 200)
	anon.call("POST", "/auth/login", obj{"email": emailB, "password": "rahasia123"}, 200)
	b.token = session["token"].(string)
	b.call("PUT", "/me/password", obj{"newPassword": "sandi-baru-123"}, 400)
	b.call("PUT", "/me/password", obj{"currentPassword": "rahasia123", "newPassword": "sandi-baru-123"}, 200)
	anon.call("POST", "/auth/login", obj{"email": emailB, "password": "sandi-baru-123"}, 200)
}
