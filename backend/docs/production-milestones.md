# 4.2 Production Milestone Tracking

## API contract

All routes require an active authenticated account. Buyer access is scoped by order buyer ID; manufacturer access by ownership of the assigned workshop. Unrelated participants receive 404 for an order or milestone; wrong roles receive 403.

- `GET /api/production/orders`: compact list of orders belonging to the caller (including pending and historical orders).
- `GET /api/orders/{id}/milestones`: ordered timeline, sorted by target date then ID; buyer or manufacturer, including historical records.
- `POST /api/orders/{id}/milestones`: assigned manufacturer only. JSON: `stage`, `target_date` (RFC3339 timestamp), optional `evidence` (plain text), optional `requires_sample_approval` (boolean). Creates `planned` milestone (201).
- `PATCH /api/orders/{id}/milestones/{milestoneId}`: assigned manufacturer only. JSON: any of `stage`, `target_date`, `status`, `evidence`. Returns updated record (200). Unknown fields rejected; the sample requirement is fixed at creation.

Writes require both `buyer_confirmed` and `workshop_confirmed` and `status=in-production` (409 otherwise). Planned can advance to in-progress or done; in-progress can advance to done. Same status is permitted. Done cannot be reopened or have its stage/target changed; evidence may be corrected while the order remains in production. `actual_date` is server time of the latest lifecycle transition, null while planned. `updated_at` also records other edits. `effective_status=overdue` is derived at read time for unfinished records when the target time is reached. Stored status remains planned/in-progress; clients must not submit overdue. Past target dates are permitted to represent delayed stages. Evidence is text, not file upload or public storage.

## Integration contracts and limitations

GORM adds `requires_sample_approval` with a default of false. The assigned manufacturer selects that requirement when creating a milestone. A gated stage can advance once the most recent sample for the order is approved.

The order participants can read the latest sample with `GET /api/orders/{id}/samples`. The manufacturer submits measurements and optional notes with `POST` on the same path. The buyer approves or rejects the latest submitted sample with `PATCH /api/orders/{id}/samples/{sampleId}`. Order confirmation, sample writes, and milestone writes lock the order row to serialize lifecycle changes.

## Testing

Use a dedicated local PostgreSQL database, never production. Set `TEST_DATABASE_URL` and run `go test ./internal/handlers -run '^TestProductionMilestonesAPI$' -count=1 -v` and `go test ./internal/services -run '^TestMilestoneRules$' -count=1 -v`. The API test creates fixtures inside a rolled-back transaction and uses the existing migration. Run the full suite, vet and build before pushing.
