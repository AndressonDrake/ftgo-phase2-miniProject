# Academic Journal & Research Paper Rental API

FTGO Phase 2 Mini Project — Individual

## Theme
Academic Journal / Research Paper Rental

## Stack
- Language : Go 1.21+
- Framework: Echo v4
- Database : MySQL (Railway)
- Auth     : JWT
- Docs     : Swaggo (auto-generated Swagger UI)
- Email    : Brevo REST API
- Deploy   : Railway

## Folder Structure
```
.
├── main.go
├── .env
├── .env.example
├── migration.sql
├── go.mod
├── config/         DB connection
├── models/         Struct definitions
├── repositories/   DB query interfaces + implementations
├── services/       Business logic
├── handlers/       HTTP layer (Echo handlers)
├── middleware/     JWT auth middleware
├── helpers/        Email helper (Brevo)
├── docs/           Auto-generated Swagger docs
└── tests/          Unit tests with mocks
```

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and fill in credentials
3. Run `migration.sql` against your MySQL instance
4. Install swag CLI: `go install github.com/swaggo/swag/cmd/swag@latest`
5. Generate docs: `swag init`
6. Run: `go run main.go`
7. Swagger UI: `http://localhost:8000/swagger/index.html`

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | /api/register | No | Register new user |
| POST | /api/login | No | Login, returns JWT |
| GET | /api/papers | No | List all papers |
| GET | /api/papers/:id | No | Paper detail |
| POST | /api/papers | Admin | Add new paper |
| PUT | /api/papers/:id | Admin | Update paper |
| DELETE | /api/papers/:id | Admin | Delete paper |
| POST | /api/rentals | User | Rent a paper |
| GET | /api/rentals/history | User | My rental history |
| PUT | /api/rentals/:id/return | User | Return a paper |
| GET | /api/users/profile | User | View profile + deposit |
| POST | /api/users/deposit | User | Top up deposit |

## Deployment
Deployed on Railway. Environment variables configured via Railway dashboard.
