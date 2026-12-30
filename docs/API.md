# API

Base path `/api/v1`. JSON. Errors are `{"error": "message"}`. Dates are `YYYY-MM-DD`.
Everything except `/auth/*` needs `Authorization: Bearer <token>`.

Sign-in replies are `{token, user}`, or `{mfaRequired: true, mfaToken}` when 2FA is on.

| Method and path | Body |
|---|---|
| POST `/auth/register` | name, email, password (8+) |
| POST `/auth/login` | email, password |
| POST `/auth/google` | idToken |
| POST `/auth/firebase` | idToken (Yahoo, or Google from a browser) |
| POST `/auth/otp/request` | email |
| POST `/auth/otp/verify` | email, code |
| POST `/auth/2fa/verify` | mfaToken, code (authenticator or recovery) |
| GET, PUT `/me` | name, username, phone |
| POST, DELETE `/me/avatar` | multipart `avatar`, JPG/PNG/WebP up to 2 MB |
| PUT `/me/password` | currentPassword, newPassword |
| POST `/me/2fa/setup`, `/enable`, `/disable` | code (enable, disable) |
| GET, POST `/family` | name |
| POST `/family/join` | code |
| POST `/family/leave` | |
| POST `/family/invite-code` | head only |
| DELETE `/family/members/:id` | head only |

The routes below take `?scope=personal` (default) or `?scope=family`.

| Method and path | Notes |
|---|---|
| GET, POST `/categories`; PUT, DELETE `/categories/:id` | name, icon, color, monthlyLimit, isIncome |
| GET, POST `/transactions`; GET, PUT, DELETE `/transactions/:id` | amount, type, categoryId, date, title, note. List takes `from`, `to` |
| GET, POST, DELETE `/transactions/:id/receipt` | Photo of the receipt. POST takes multipart `receipt`, JPG/PNG/WebP up to 5 MB. `receipt` on a transaction is null without one |
| GET `/summary?date=` | budget, day totals, spent and left as of the date, month totals, per category |
| PUT `/budgets/:month` | `YYYY-MM`, amount |
| GET, POST `/assets`; PUT, DELETE `/assets/:id` | name, type, value, note |

Asset types: cash, bank, ewallet, investment, property, vehicle, other.
