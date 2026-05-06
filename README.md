# Performance Review & Goal-Tracking Tool

An internal HR-tooling web app for managers and employees to set quarterly goals, leave structured feedback, and track progress. Built with Go (Gin), React + TypeScript, and PostgreSQL.

> Built as a UCM coursework project. Demonstrates Strategy / Factory / Observer design patterns, JWT auth, and SendGrid email notifications.

## Architecture

```
┌─────────────────┐                ┌──────────────────────┐
│  React + TS UI  │ ─── /api ────► │  Go (Gin) backend    │
│  (Vite, :5176)  │                │  :8084 (JWT)         │
└─────────────────┘                └──────────┬───────────┘
                                              │
                                       ┌──────┴──────┐
                                       │  PostgreSQL │
                                       │     16      │
                                       └─────────────┘
                                              │
                                              │ async events
                                              ▼
                                       ┌──────────────┐
                                       │  Observers   │
                                       │  (log,       │
                                       │   SendGrid)  │
                                       └──────────────┘
```

## Design patterns

| Pattern | Where | Why |
|---|---|---|
| **Strategy** | `internal/services/templates.go` | 4 review templates (quarterly, annual, probation, promotion) — each has its own validation rules |
| **Factory** | `TemplateFactory.For(...)` and `GoalFactory.ValidatorFor(...)` | Picks the right template/validator at request time |
| **Observer** | `internal/notifier/notifier.go` | Async fan-out for review-submitted, goal-completed, goal-at-risk events |
| **Repository** | `internal/db/repo.go` | All SQL behind a typed Repo struct — handlers stay thin |

## Run it locally

### Prerequisites

- Go 1.22+, Node.js 20+
- Docker (only for Postgres) — or install Postgres natively

### 1. Start Postgres + load schema

```bash
docker compose up -d db

# Wait ~5 s, then load schema and seed:
docker compose exec -T db psql -U postgres -d perf_review < backend/internal/db/schema.sql
docker compose exec -T db psql -U postgres -d perf_review < backend/internal/db/seed.sql
```

### 2. Run the Go backend

```bash
cd backend
go mod download
go run ./cmd
# → :8084
```

### 3. Run the frontend

```bash
cd frontend
npm install
npm run dev
# → http://localhost:5176
```

### Demo logins (password is `password` for all)

```
admin@example.com     → admin
manager@example.com   → manager (Maya — has Eshan as a direct report)
employee@example.com  → employee (Eshan — has 2 goals seeded)
```

## Tests

```bash
cd backend
go test ./...
```

Covers the template strategies (rating bounds, length requirements per template) and the goal validators (KPIs need targets, projects need due dates, etc.).

## Email notifications (optional)

To wire up real emails via SendGrid:

```bash
export SENDGRID_API_KEY=SG.your_key_here
go run ./cmd
```

Without `SENDGRID_API_KEY`, the observer logs what it *would* send — useful for local dev.

## Tech stack

| Layer | Tool |
|---|---|
| Backend | Go 1.22, Gin, pgx, jwt-go, bcrypt |
| Frontend | React 18, TypeScript 5, Vite, Tailwind, React Query, Zustand |
| Database | PostgreSQL 16 |
| Auth | JWT (HS256) |
| Email | SendGrid (stub when key absent) |

## License

MIT
