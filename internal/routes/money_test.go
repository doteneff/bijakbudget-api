package routes

import (
	"bytes"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"regexp"
	"sync"
	"testing"
	"time"

	"encoding/json"
)

func TestBudgetCarriesOver(t *testing.T) {
	a := client{t: t, router: testRouter(t)}.register(fmt.Sprintf("carry%d@example.com", time.Now().UnixNano()))
	check := func(date string, budget, month any) {
		t.Helper()
		got := a.call("GET", "/summary?date="+date, nil, 200).(obj)
		if got["budget"] != budget || got["budgetMonth"] != month {
			t.Errorf("%s: budget %v from %v, want %v from %v", date, got["budget"], got["budgetMonth"], budget, month)
		}
	}
	a.call("PUT", "/budgets/2026-11", obj{"amount": 5_000_000}, 204)
	check("2026-10-31", nil, nil)
	check("2026-11-01", 5e6, "2026-11")
	check("2027-01-15", 5e6, "2026-11")
	a.call("PUT", "/budgets/2027-01", obj{"amount": 6_000_000}, 204)
	check("2026-12-15", 5e6, "2026-11")
	check("2027-01-15", 6e6, "2027-01")
	check("2027-02-01", 6e6, "2027-01")
}

func TestWalletFollowsTransactions(t *testing.T) {
	router := testRouter(t)
	run := time.Now().UnixNano()
	a := client{t: t, router: router}.register(fmt.Sprintf("wallet-a%d@example.com", run))
	b := client{t: t, router: router}.register(fmt.Sprintf("wallet-b%d@example.com", run))
	asset := func(c client, name, kind string, value float64) string {
		t.Helper()
		return c.call("POST", "/assets", obj{"name": name, "type": kind, "value": value}, 201).(obj)["id"].(string)
	}
	balance := func(id string, want float64) {
		t.Helper()
		for _, item := range a.call("GET", "/assets", nil, 200).([]any) {
			if item.(obj)["id"] == id {
				if item.(obj)["value"] != want {
					t.Errorf("balance = %v, want %v", item.(obj)["value"], want)
				}
				return
			}
		}
		t.Errorf("asset %s missing", id)
	}
	food, salary := a.categoryID("personal", false), a.categoryID("personal", true)
	entry := func(kind, category string, amount float64, wallet any) obj {
		return obj{"amount": amount, "type": kind, "categoryId": category, "date": "2026-12-05", "assetId": wallet}
	}
	bca, cash := asset(a, "BCA", "bank", 1_000_000), asset(a, "Tunai", "cash", 100_000)
	gold := asset(a, "Emas", "investment", 100)

	spent := a.call("POST", "/transactions", entry("expense", food, 250_000, bca), 201).(obj)
	if spent["asset"].(obj)["name"] != "BCA" {
		t.Errorf("wallet not returned: %v", spent["asset"])
	}
	balance(bca, 750_000)
	path := "/transactions/" + spent["id"].(string)
	a.call("PUT", path, entry("expense", food, 300_000, bca), 200)
	balance(bca, 700_000)
	a.call("PUT", path, entry("expense", food, 150_000.5, cash), 200) // may go below zero
	balance(bca, 1_000_000)
	balance(cash, -50_000.5)
	a.call("PUT", path, entry("income", salary, 20_000, cash), 200)
	balance(cash, 120_000)
	a.call("PUT", path, entry("expense", food, 20_000, nil), 200)
	balance(cash, 100_000)
	a.call("PUT", path, entry("expense", food, 20_000, cash), 200)
	a.call("DELETE", path, nil, 204)
	a.call("DELETE", path, nil, 404)
	balance(cash, 100_000)

	// Only wallets in the same book.
	for _, wallet := range []any{gold, asset(b, "BCA", "bank", 1), "nonsense"} {
		a.call("POST", "/transactions", entry("expense", food, 1, wallet), 400)
	}

	// Renaming leaves the balance alone, and a deleted wallet stays on old entries.
	a.call("PUT", "/assets/"+bca, obj{"name": "BCA Utama", "type": "bank"}, 200)
	balance(bca, 1_000_000)
	a.call("POST", "/assets", obj{"name": "x", "type": "bank"}, 400)
	kept := a.call("POST", "/transactions", entry("expense", food, 10_000, cash), 201).(obj)["id"].(string)
	a.call("DELETE", "/assets/"+cash, nil, 204)
	a.call("PUT", "/transactions/"+kept, entry("expense", food, 15_000, cash), 200)
	a.call("POST", "/transactions", entry("expense", food, 1, cash), 400)

	// Payments made at the same moment all count.
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			post(a, "/transactions", entry("expense", food, 1_000, bca))
		}()
	}
	wg.Wait()
	balance(bca, 990_000)
}

// post is safe to use from other goroutines, unlike call.
func post(c client, path string, body obj) int {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/v1"+path, bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+c.token)
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	return rec.Code
}

func TestBills(t *testing.T) {
	router := testRouter(t)
	run := time.Now().UnixNano()
	a := client{t: t, router: router}.register(fmt.Sprintf("bill-a%d@example.com", run))
	b := client{t: t, router: router}.register(fmt.Sprintf("bill-b%d@example.com", run))
	food := a.categoryID("personal", false)
	wallet := a.call("POST", "/assets", obj{"name": "BCA", "type": "bank", "value": 1_000_000}, 201).(obj)["id"].(string)

	input := func(frequency, due string, left any) obj {
		return obj{"name": "Listrik", "amount": 300_000, "categoryId": food, "assetId": wallet,
			"frequency": frequency, "nextDue": due, "paymentsLeft": left}
	}
	create := func(in obj) string {
		t.Helper()
		return "/bills/" + a.call("POST", "/bills", in, 201).(obj)["id"].(string)
	}
	pay := func(path, due string, want int) any {
		t.Helper()
		return a.call("POST", path+"/pay", obj{"dueDate": due, "amount": 310_000, "date": "2026-12-30", "assetId": wallet}, want)
	}
	due := func(path string) any {
		t.Helper()
		for _, item := range a.call("GET", "/bills", nil, 200).([]any) {
			if "/bills/"+item.(obj)["id"].(string) == path {
				return item.(obj)["nextDue"]
			}
		}
		return nil
	}

	// The 31st survives short months, also when the bill is edited in between.
	monthly := create(input("monthly", "2026-12-31", nil))
	paid := pay(monthly, "2026-12-31", 201).(obj)
	if paid["title"] != "Listrik" || paid["amount"] != 310_000.0 || paid["type"] != "expense" {
		t.Errorf("recorded: %v", paid)
	}
	pay(monthly, "2026-12-31", 409) // the partner taps "pay" as well
	pay(monthly, "2027-01-31", 201)
	if got := due(monthly); got != "2027-02-28" {
		t.Errorf("after January: %v", got)
	}
	a.call("PUT", monthly, input("monthly", "2027-02-28", nil), 200)
	pay(monthly, "2027-02-28", 201)
	if got := due(monthly); got != "2027-03-31" {
		t.Errorf("after February: %v", got)
	}
	if got := a.call("GET", "/assets", nil, 200).([]any)[0].(obj)["value"]; got != 70_000.0 {
		t.Errorf("wallet after three payments: %v", got)
	}

	for frequency, want := range map[string]string{"weekly": "2028-03-07", "yearly": "2029-02-28"} {
		path := create(input(frequency, "2028-02-29", nil))
		pay(path, "2028-02-29", 201)
		if got := due(path); got != want {
			t.Errorf("%s: %v, want %s", frequency, got, want)
		}
	}

	// Installments end after the last payment.
	loan := create(input("monthly", "2026-12-10", 2))
	following := func() any {
		return a.call("PUT", loan, input("monthly", due(loan).(string), nil), 200).(obj)["followingDue"]
	}
	if got := following(); got != "2027-01-10" {
		t.Errorf("following due date: %v", got)
	}
	if got := a.call("PUT", loan, input("monthly", "2026-12-10", 1), 200).(obj)["followingDue"]; got != nil {
		t.Errorf("the last installment has a following due date: %v", got)
	}
	a.call("PUT", loan, input("monthly", "2026-12-10", 2), 200)
	pay(loan, "2026-12-10", 201)
	pay(loan, "2027-01-10", 201)
	if due(loan) != nil {
		t.Error("finished installment is still listed")
	}
	pay(loan, "2027-02-10", 404)

	// Two people paying at the same moment record it once.
	race := create(input("monthly", "2026-12-15", nil))
	codes := make([]int, 6)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = post(a, race+"/pay", obj{"dueDate": "2026-12-15", "amount": 1, "date": "2026-12-15"})
		}()
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		if code == 201 {
			created++
		} else if code != 409 {
			t.Errorf("unexpected status %d", code)
		}
	}
	if created != 1 {
		t.Errorf("paid %d times at once", created)
	}

	// Bills are private to the book and validated.
	b.call("PUT", race, input("monthly", "2026-12-15", nil), 404)
	b.call("DELETE", race, nil, 404)
	b.call("POST", race+"/pay", obj{"dueDate": "2027-01-15", "amount": 1, "date": "2026-12-15"}, 404)
	b.call("POST", "/bills", input("monthly", "2026-12-15", nil), 400)
	a.call("POST", "/bills", input("daily", "2026-12-15", nil), 400)
	a.call("POST", "/bills", input("monthly", "2026-12-15", 0), 400)
	a.call("DELETE", race, nil, 204)
	if due(race) != nil {
		t.Error("deleted bill is still listed")
	}
}

func TestResetPassword(t *testing.T) {
	anon := client{t: t, router: testRouter(t)}
	run := time.Now().UnixNano()
	email := fmt.Sprintf("reset%d@example.com", run)
	old := anon.register(email)
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	codeFor := func(address string) string {
		t.Helper()
		logs.Reset()
		anon.call("POST", "/auth/otp/request", obj{"email": address}, 204)
		return regexp.MustCompile(`: (\d{6})`).FindStringSubmatch(logs.String())[1]
	}
	reset := func(address, code, password string, want int) any {
		t.Helper()
		return anon.call("POST", "/auth/password/reset", obj{"email": address, "code": code, "password": password}, want)
	}

	code := codeFor(email)
	reset(email, code, "pendek", 400) // does not use up the code
	reset(email, "abc", "sandi-baru-123", 401)
	token := reset(email, code, "sandi-baru-123", 200).(obj)["token"].(string)
	reset(email, code, "sandi-lain-123", 401)
	old.call("GET", "/me", nil, 401)
	client{t: t, router: anon.router, token: token}.call("GET", "/me", nil, 200)
	anon.call("POST", "/auth/login", obj{"email": email, "password": "rahasia123"}, 401)
	anon.call("POST", "/auth/login", obj{"email": email, "password": "sandi-baru-123"}, 200)

	// It never creates an account.
	stranger := fmt.Sprintf("none%d@example.com", run)
	reset(stranger, codeFor(stranger), "sandi-baru-123", 404)
	anon.call("POST", "/auth/login", obj{"email": stranger, "password": "sandi-baru-123"}, 401)
}
