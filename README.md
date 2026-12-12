# FactoryMatch

FactoryMatch is a B2B manufacturing sourcing platform for Bangladesh, built by
CSE471 Group 8. Buyers publish requests for quotation (RFQs), verified
manufacturers respond with quotations, and accepted quotations become
manufacturing orders that are tracked through sampling, production,
inspection, and delivery.

## Tech stack

| Layer | Choice |
| ----- | ------ |
| Backend | Go 1.25.1, standard library `net/http` |
| Frontend | React 19 + Vite 8 (JavaScript) |
| Styling | Tailwind CSS v4 |
| Routing / server state | React Router 7, TanStack Query 5 |
| Database | PostgreSQL 16 |
| ORM | GORM |
| Auth | bcrypt passwords, HMAC-SHA256 JWT (24 h) |

## Current status

The backend is partially implemented (51 routes mounted, including
`OPTIONS /api/`, `/healthz`, and static uploads). The frontend structure is
in place: Tailwind v4, React Router, and TanStack Query are wired, with a
route registry and shared layout components. Capability catalogue, RFQ
invitation, and clarification pages call their APIs, but frontend sign-in and
session restoration are not wired yet, so those pages are not reachable
end-to-end through normal sign-in. Most other feature routes remain page
shells.

| Feature | Status |
| ------- | ------ |
| C.1 Registration & login | Done |
| C.2 Admin verification & access management | Done (verification documents deferred) |
| 1.1 Buyer organization profile (+ RFQ/order history) | Done |
| 1.2 Manufacturer workshop profile + photos | Done |
| 1.3 Capability catalogue | Partial (catalogue API and page; app sign-in UI remains unwired) |
| 1.4 Workshop search | Done |
| 1.5 Workshop shortlisting | Done |
| Module 2 (2.1–2.5 RFQ creation, drawings, matching, clarifications, status) | Partial (2.1, 2.3, 2.4, and 2.5 backends; drawings remain planned; frontend auth remains unwired) |
| 3.3 Quotation comparison | Done |
| 3.1, 3.2, 3.4, 3.5 (quotation submission/revision, award, order generation) | Not started |
| Module 4 (4.1–4.5 samples, milestones, inspections, delivery, dashboard) | Not started |
| Frontend pages | Capability, invitation, and clarification pages are API-wired but frontend-partial until sign-in/session restoration lands; remaining routes mostly shells |

Note: buyer RFQ/order history and quotation comparison return real data only
once Module 2/3 endpoints exist to create RFQs, quotations, and orders; until
then they work against seeded database rows.

## Layout

```
factorymatch/
  docker-compose.yml   PostgreSQL 16 for local development
  backend/             Go API — see backend/README.md
    cmd/server/        entry point
    internal/          config, db, models, auth, middleware, services, handlers
  frontend/            React + Vite app — see frontend/README.md
    src/               App.jsx, main.jsx, index.css (starter page for now)
```

## Run it locally

Prerequisites: Go 1.25.1, Node.js (for Vite 8), Docker with Compose.

```bash
# 1. Database (from the repo root)
docker compose up -d db

# 2. Backend (terminal 1, from the repo root)
cd backend
export DATABASE_URL="postgres://factorymatch:factorymatch@localhost:5432/factorymatch?sslmode=disable"
export JWT_SECRET="change-me-for-local-dev"
export FRONTEND_ORIGIN="http://localhost:5173"
go run ./cmd/server        # http://localhost:8080, GET /healthz
```

The backend reads configuration from environment variables only; it does not
load a `.env` file automatically. `backend/.env.example` documents the
variables. Without `DATABASE_URL` the server still starts and answers
`/healthz`, but database-backed routes return 503.

```bash
# 3. Frontend (terminal 2, from the repo root)
cd frontend
cp .env.example .env       # VITE_API_URL=http://localhost:8080
npm install
npm run dev                # http://localhost:5173
```

## Contributing

### Who owns what

| Area | Owner | Jira |
| ---- | ----- | ---- |
| C.1 Registration & login | Arafat Rahman Siam | FAC-8 |
| C.2 Admin verification & access | Arafat Rahman Siam | FAC-41 |
| 1.2 Workshop profile | Arafat Rahman Siam | FAC-6 |
| 2.2 Technical drawing upload | Arafat Rahman Siam | FAC-36 |
| 1.1 Buyer profile + history | Abdullah Al Noman | FAC-5 |
| 1.4 Workshop search | Abdullah Al Noman | FAC-3 |
| 2.1 RFQ creation | Abdullah Al Noman | FAC-27 |
| 1.3 Capability catalogue | Ziaur Rahman Zia | FAC-7 |
| 1.5 Shortlisting | Abrar Md. Mohtasim Mahir | FAC-4 |

Remaining Module 2–4 cards are on the Jira board, mostly unassigned. Work
only on your own area; if a change touches someone else's feature, talk to
them first.

### Branch workflow

Never push directly to `main`.

```bash
git switch main
git pull
git switch -c feature/FAC-36-drawing-upload
```

| Kind | Format | Example |
| ---- | ------ | ------- |
| Feature | `feature/<Jira-key>-<short-name>` | `feature/FAC-36-drawing-upload` |
| Fix | `fix/<Jira-key>-<short-name>` | `fix/FAC-18-login-401-message` |
| Docs | `docs/<short-name>` | `docs/readme-backend-setup` |

One branch per feature or fix.

### Before you push

```bash
gofmt -l backend/                    # must print nothing
cd backend && go vet ./... && go test ./... && go build ./...
cd ../frontend && npm run lint && npm run build
```

### Commit and open a PR

```bash
git add <only the files you changed>
git commit -m "feat(backend): add drawing upload (FAC-36)"
git push -u origin feature/FAC-36-drawing-upload
```

Open a pull request to `main` on GitHub. In the description, write what the
change does, the Jira card, and how you tested it. Ask one teammate to review
before merging. After merge, delete the branch locally and on GitHub.

### Rules

- Never commit `.env`, `node_modules/`, `dist/`, or `uploads/`.
- Keep PRs small: one feature, one review.
- Don't rewrite history on `main` (no force-push).
