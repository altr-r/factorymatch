# FactoryMatch

FactoryMatch is a B2B manufacturing sourcing platform for Bangladesh, built by
CSE471 Group 8. Buyers publish requests for quotation (RFQs), verified
manufacturers respond with quotations, and awarded quotations become
manufacturing orders that both parties review and confirm before production
tracking begins.

## Tech stack

| Layer | Choice |
| ----- | ------ |
| Backend | Go 1.25.1, standard library `net/http` |
| Frontend | React 19 + Vite 8 (JavaScript) |
| Styling | Tailwind CSS v4 |
| Routing / server state | React Router 7, TanStack Query 5 |
| Database | PostgreSQL 16 |
| ORM | GORM |
| Auth | bcrypt passwords, HMAC-SHA256 JWT (24 h), token-version revocation |
| File storage | Cloudinary authenticated raw assets (drawings, sample, inspection and workshop photos) |
| Email | Resend (optional; award and password-reset email) |

## Current status

Buyers, manufacturers, and administrators use the same app. The implemented
workflow covers registration and account recovery, administrator workshop
verification and user-access management, workshop profiles and capabilities,
workshop search and shortlisting, RFQ creation and status management, technical
drawing revisions, matching and invitations, clarifications, quotation
submission and comparison, supplier award, manufacturing-order review and
confirmation, sample approval, quality inspection records, and production
milestones.

Manufacturing orders snapshot the awarded specification, including the latest
revision of each drawing at award time. Buyer and manufacturer confirm the
order separately; production tracking starts only after both confirm.

Not yet implemented or incomplete:

- 3.2 quotation revision/withdrawal workflow beyond submitting a new version
- 4.4 delivery and acceptance confirmation
- 4.5 order dashboard and performance reporting
- Administrator supporting-document review for workshop verification

## Layout

```text
factorymatch/
  docker-compose.yml   PostgreSQL 16 for local development
  backend/             Go API — see backend/README.md
    cmd/server/        API entry point
    cmd/seed/          local demo-data seed
    internal/          config, db, models, auth, middleware, services, handlers
  frontend/            React + Vite app — see frontend/README.md
    src/               React workspace, routes, and features
```

## Run it locally

Prerequisites: Go 1.25.1, Node.js for Vite 8, and Docker with Compose.

```bash
# 1. Database (from the repo root)
docker compose up -d db

# 2. Backend configuration
cp backend/.env.example backend/.env
# Edit backend/.env: set DATABASE_URL and JWT_SECRET.
# Set Cloudinary values to enable drawing, sample, inspection-photo, and workshop-photo
# upload and viewing; without them those routes return 503.
# Set Resend values to enable award/password-reset email.

# 3. Backend (terminal 1)
cd backend
go run ./cmd/server        # http://localhost:8080, GET /healthz
```

The backend loads `backend/.env` through godotenv. Process environment
variables take precedence. Without `DATABASE_URL`, `/healthz` is available and
database-backed routes return 503.

```bash
# 4. Frontend (terminal 2, from the repo root)
cd frontend
cp .env.example .env       # VITE_API_URL=http://localhost:8080
npm install
npm run dev                # http://localhost:5173
```

## Demo data

For a local demonstration, set `DATABASE_URL`, `DEMO_SEED=true`, and
`DEMO_SEED_PASSWORD` in `backend/.env`, then run:

```bash
cd backend
go run ./cmd/seed
```

The seed is idempotent. It creates local admin, buyer, and manufacturer
accounts, approved workshops with capabilities, a buyer organization, and an
open CNC machining/Aluminium RFQ matching two workshops. See
`backend/cmd/seed/DEMO-DATA.md` for account addresses. Do not run the seed
against production or a shared database.

Without demo data, register accounts normally. To bootstrap the first
administrator, register the dedicated admin account, set
`INITIAL_ADMIN_EMAIL` to that address in `backend/.env`, restart the API, and
sign in again. The administrator can then approve workshops from the
verification queue.

## Contributing

### Ownership

| Area | Owner | Jira |
| ---- | ----- | ---- |
| C.1 Registration & login | Arafat Rahman Siam | FAC-8 |
| C.2 Admin verification & access | Arafat Rahman Siam | FAC-41 |
| 1.2 Workshop profile | Arafat Rahman Siam | FAC-6 |
| 2.2 Technical drawing upload | Arafat Rahman Siam | FAC-36 |
| 3.5 Manufacturing order generation | Arafat Rahman Siam | FAC-33 |
| 4.1 Prototype/sample approval | Arafat Rahman Siam | FAC-29 |
| 1.1 Buyer profile + history | Abdullah Al Noman | FAC-5 |
| 1.4 Workshop search | Abdullah Al Noman | FAC-3 |
| 2.1 RFQ creation | Abdullah Al Noman | FAC-27 |
| 1.3 Capability catalogue | Ziaur Rahman Zia | FAC-7 |
| 2.3 Matching & invitations | Ziaur Rahman Zia | FAC-38 |
| 2.4 Clarifications | Ziaur Rahman Zia | FAC-37 |
| 1.5 Shortlisting | Abrar Md. Mohtasim Mahir | FAC-4 |
| 2.5 RFQ status/deadlines | Abrar Md. Mohtasim Mahir | FAC-34 |
| 3.1 Quotation submission | Abrar Md. Mohtasim Mahir | FAC-30 |
| 3.4 Supplier award | Abrar Md. Mohtasim Mahir | FAC-35 |
| 4.2 Production milestones | Abrar Md. Mohtasim Mahir | FAC-32 |

Work only on your own area; if a change touches someone else's feature, talk to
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
| Fix | `fix/<short-name>` | `fix/role-aware-navigation` |
| Docs | `docs/<short-name>` | `docs/update-readme` |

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
git commit -m "docs: update project README"
git push -u origin docs/update-readme
```

Open a pull request to `main` on GitHub. In the description, write what the
change does, the Jira card if any, and how you tested it.

### Rules

- Never commit `.env`, `node_modules/`, `dist/`, or `uploads/`.
- Keep PRs small: one feature or fix per PR.
- Don't rewrite history on `main` (no force-push).
