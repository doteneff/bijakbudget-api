# Backend progress (2026-12-30)

The app-side counterpart is in `bijakbudget-app/docs/PROGRESS.md`.

## Done

| Requirement | How |
|---|---|
| Monthly starting budget | `PUT /budgets/:month`, one per book and month; a month without one uses the latest earlier budget |
| Record expenses and income | CRUD `/transactions`, validated against the book's categories |
| Today's spending, budget on any date | `GET /summary?date=` |
| Assets | CRUD `/assets` (manual values) |
| Wallet balances | `assetId` on a transaction moves the balance of a cash, bank or e-wallet asset |
| Bills and installments | CRUD `/bills`, `POST /bills/:id/pay` (one payment per due date) |
| Gmail and Yahoo sign-in | `/auth/google`; `/auth/firebase` for Yahoo |
| Registering | `/auth/register/code` emails a code; `/auth/register` creates the account only with that code |
| Forgotten password | `/auth/otp/request` emails a code, `/auth/password/reset` sets a new password with it |
| Authenticator app (TOTP) | Setup, enable, disable, 8 one-time recovery codes |
| Family accounts | Create, join by invite code, leave, remove member, rotate code |
| Personal or family budgeting | `?scope=personal` or `?scope=family` |
| Edit profile | Name, username, phone, avatar upload |

## Problems found in the previous code, now fixed

- No endpoint required authentication: anyone could read, change or delete all data.
- `JWT_SECRET` was read before `.env` was loaded, so tokens were signed with a hardcoded key.
  The server now refuses to start without a secret of 32+ characters.
- Google sign-in with an empty `GOOGLE_CLIENT_ID` would have accepted tokens issued to any app.
- `DECIMAL(10,2)` limited amounts to below Rp 100.000.000.
- Categories had no owner and were shared by every user.
- `internal/config/database.go` did not compile (unused import).

## Behaviour worth knowing

- **Personal data is private.** The family book is separate; members never see each other's
  personal entries. Any member can edit or delete entries in the family book.
- Income does not increase the budget. Remaining = starting budget minus expenses.
- When an email address is proven for the first time (Google or Yahoo) on a password account
  that never verified it, the password stays. Only accounts made before registering needed a code
  can be unverified. They keep working. If someone else made one with your address, "Lupa kata
  sandi" gives it to you and signs them out.
- Nothing is stored for an unfinished registration, so it never holds an address.
- Android apps from before the code step cannot register. They are told to update or use the web
  app; signing in still works.
- 5 wrong passwords or 2FA codes lock the account for 15 minutes.
- Sessions last 30 days. Changing password or 2FA signs out other devices.
- Existing data: migration 000002 converts transaction timestamps to Asia/Jakarta dates and gives
  old categories an owner. A category with no transactions, in a database with several users, stays
  unowned and invisible.

## Not done

- Bank or wallet connection (postponed as requested).
- Rate limiting per IP address. Add it (or a reverse proxy rule) before going public; the
  per-account lock can also be triggered by someone else on purpose.
- TOTP secrets are stored unencrypted in the database. Encrypt them before production.
- HTTPS, deployment, database backups.
- Account deletion.
- Transfers between two wallets.

## Verification

- `go vet ./...` clean.
- Unit tests: TOTP against RFC 6238 vectors, replay and token-type checks.
- Integration test (`internal/routes/api_test.go`) against PostgreSQL 16.
- Migrations applied on a throwaway database with sample old-format rows. **Not applied to your
  database.**
- Google, Yahoo and real SMTP delivery were **not** exercised; they need real accounts.
