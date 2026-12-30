# Setup

## 1. Environment
Copy `.env.example` to `.env` and fill it in. `JWT_SECRET` and `FIREBASE_PROJECT_ID` were already
appended to your existing `.env` on 2026-12-08.

## 2. Database migration
Back up first. `000002` changes column types.

```bash
pg_dump -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f backup.sql
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -v ON_ERROR_STOP=1 -f migrations/000002_features.up.sql
```
Then run `000003_receipts.up.sql` and `000004_bills_wallets.up.sql` the same way; without them, saving a
transaction fails.
For an empty database run `000001_init_schema.up.sql` first. The server does not migrate on start.

## 3. Run
```bash
go run ./cmd/api
```

## 4. Sign-in providers
- **Google:** `GOOGLE_CLIENT_ID` must be the web client ID the app uses (it matched when checked).
- **Yahoo:** create an app at https://developer.yahoo.com, then enable the Yahoo provider under
  Firebase console > Authentication > Sign-in method with that client ID and secret. Add Firebase's
  redirect URL to the Yahoo app.
- **Email codes:** set the `SMTP_*` variables. For local testing set `OTP_DEV_LOG=true` and read the
  code from the server log. Never enable that in production.

## 5. Tests
```bash
docker run -d --rm --name bb-test-pg -e POSTGRES_PASSWORD=test -e POSTGRES_DB=bb -p 55439:5432 postgres:16-alpine
for f in migrations/*.up.sql; do docker exec -i bb-test-pg psql -v ON_ERROR_STOP=1 -U postgres -d bb < $f; done
TEST_DATABASE_URL="postgres://postgres:test@localhost:55439/bb?sslmode=disable" go test ./...
docker stop bb-test-pg
```
Without `TEST_DATABASE_URL` the integration test is skipped.
