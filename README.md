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

Buyers, manufacturers, and administrators sign in through the same app.
The sourcing workflow runs from approved workshop profiles through RFQs and
supplier awards to production milestones.

| Feature | Where to use it |
| ------- | --------------- |
| 1.5 Workshop shortlisting | Save workshops from `/search` or their profiles, manage `/shortlist`, and invite saved workshops from an open RFQ. |
| 2.5 RFQ status and deadline management | Draft and publish from `/rfqs`. The RFQ detail shows the quotation deadline and lets the buyer close or cancel the request. |
| 3.3 Quotation comparison | Accepted invitees submit and revise offers. Buyers choose an RFQ from `/quotations` to compare latest versions side by side. |
| 3.4 Supplier selection and award confirmation | Confirm an eligible offer on the comparison page. The supplier sees their own outcome and the winner can confirm the order in `/orders`. |
| 4.2 Production milestones | Open a confirmed order at `/production/milestones`. Manufacturers maintain progress and buyers review it. Buyers can review a sample where a stage requires approval. |

Supplier award email uses optional Resend settings. See [supplier award
configuration](backend/docs/supplier-award.md).

## Layout

```
factorymatch/
  docker-compose.yml   PostgreSQL 16 for local development
  backend/             Go API — see backend/README.md
    cmd/server/        entry point
    internal/          config, db, models, auth, middleware, services, handlers
  frontend/            React + Vite app — see frontend/README.md
    src/               React workspace, routes, and features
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
export LISTEN_HOST="127.0.0.1"
go run ./cmd/server        # http://localhost:8080, GET /healthz
```

The backend reads process environment variables and local `.env` files.
`backend/.env.example` documents the settings. Without `DATABASE_URL`,
`/healthz` is available and database-backed routes return 503.

```bash
# 3. Frontend (terminal 2, from the repo root)
cd frontend
cp .env.example .env       # VITE_API_URL=http://localhost:8080
npm install
npm run dev                # http://localhost:5173
```

For a fresh local database, register the workshop owner and submit a profile
from **My workshop**. To bootstrap the first administrator, register the
dedicated admin account, set `INITIAL_ADMIN_EMAIL` to that address, and
restart the API. Sign back in as that account and approve the workshop in
**Workshop verification**. The buyer can then find it in search.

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
