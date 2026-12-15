# FactoryMatch demo data

Creates idempotent local demo accounts, approved workshops, capabilities, buyer organization, and an open CNC machining/Aluminium RFQ that matches two workshops.

## Run

Set `DATABASE_URL`, `DEMO_SEED=true`, and `DEMO_SEED_PASSWORD` in `backend/.env`, then run from `backend/`:

```bash
go run ./cmd/seed
```

The seed loads `backend/.env` through the same godotenv-backed config loader as the server. Inline environment variables also work and take precedence.

The seed refuses to run without both variables. Re-running updates the same demo records instead of duplicating them.

## Accounts

Password for every account is the `DEMO_SEED_PASSWORD` value used for the latest seed run.

- Admin: `admin@factorymatch.local`
- Buyer: `buyer@factorymatch.local`
- Manufacturer: `manufacturer@factorymatch.local`
- Manufacturer: `manufacturer2@factorymatch.local`
- Manufacturer: `manufacturer3@factorymatch.local`

Do not run this against production or a shared database.
