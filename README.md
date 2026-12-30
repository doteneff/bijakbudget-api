# BijakBudget API

Backend for the BijakBudget app: Go, Gin, GORM, PostgreSQL.

- [Setup, migrations and tests](docs/SETUP.md)
- [Endpoints](docs/API.md)
- [What is done and what is not](docs/PROGRESS.md)

## Layout

- `internal/models` domain types
- `internal/repositories` database queries
- `internal/services` business rules and validation
- `internal/handlers` HTTP layer
- `internal/middleware` authentication, personal/family scope, CORS
- `internal/routes` wiring and endpoints
- `internal/utils` JWT, TOTP, Firebase token check, mail
