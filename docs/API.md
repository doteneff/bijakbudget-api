# API

Base path `/api/v1`. JSON. Errors are `{"error": "message"}`. Dates are `YYYY-MM-DD`.
Everything except `/auth/*` needs `Authorization: Bearer <token>`.

Sign-in replies are `{token, user}`, or `{mfaRequired: true, mfaToken}` when 2FA is on.

| Method and path | Body |
|---|---|
| POST `/auth/register/code` | email. Emails a 6-digit code; 409 if the address has an account |
| POST `/auth/register` | name, email, password (8+), code (from `/auth/register/code`). 426 without a code |
| POST `/auth/login` | email, password |
| POST `/auth/google` | idToken |
| POST `/auth/firebase` | idToken (Yahoo, or Google from a browser) |
| POST `/auth/otp/request` | email |
| POST `/auth/password/reset` | email, code (from `/auth/otp/request`), password. Signs out every device |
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
| GET, POST `/transactions`; GET, PUT, DELETE `/transactions/:id` | amount, type, categoryId, date, title, note, assetId. List takes `from`, `to` |
| GET, POST, DELETE `/transactions/:id/receipt` | Photo of the receipt. POST takes multipart `receipt`, JPG/PNG/WebP up to 5 MB. `receipt` on a transaction is null without one |
| GET `/summary?date=` | budget, budgetMonth, day totals, spent and left as of the date, month totals, per category |
| PUT `/budgets/:month` | `YYYY-MM`, amount |
| GET, POST `/assets`; PUT, DELETE `/assets/:id` | name, type, value, note. PUT without `value` keeps the balance |
| GET, POST `/bills`; PUT, DELETE `/bills/:id` | name, amount, categoryId, assetId, frequency (weekly, monthly, yearly), nextDue, paymentsLeft (null repeats forever) |
| POST `/bills/:id/pay` | dueDate, amount, date, assetId. Records an expense and moves `nextDue` on. 409 if that due date was already paid |

Asset types: cash, bank, ewallet, investment, property, vehicle, other.

`assetId` on a transaction names the cash, bank or ewallet asset it was paid from or received in. Its
value follows the transaction when that is created, edited or deleted, and may go below zero.

A month without its own budget uses the latest earlier one; `budgetMonth` says which month it is from.
