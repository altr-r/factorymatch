# 4.2 Production Milestone Tracking

## API contract

All routes require an active authenticated account. Buyer access is scoped by order buyer ID; manufacturer access by ownership of the assigned workshop. Unrelated participants receive 404 for an order or milestone; wrong roles receive 403.

- `GET /api/production/orders`: compact list of orders belonging to the caller (including pending and historical orders).
- `GET /api/orders/{id}/milestones`: ordered timeline, sorted by target date then ID; buyer or manufacturer, including historical records.
- `POST /api/orders/{id}/milestones`: assigned manufacturer only. JSON: `stage`, `target_date` (RFC3339 timestamp), optional `evidence` (plain text), optional `requires_sample_approval` (boolean). Creates `planned` milestone (201).
- `PATCH /api/orders/{id}/milestones/{milestoneId}`: assigned manufacturer only. JSON: any of `stage`, `target_date`, `status`, `evidence`. Returns updated record (200). Unknown fields rejected; the sample requirement is fixed at creation.

Writes require both `buyer_confirmed` and `workshop_confirmed` and `status=in-production` (409 otherwise). Planned can advance to in-progress or done; in-progress can advance to done. Same status is permitted. Done cannot be reopened or have its stage/target changed; evidence may be corrected while the order remains in production. `actual_date` is server time of the latest lifecycle transition, null while planned. `updated_at` also records other edits. `effective_status=overdue` is derived at read time for unfinished records when the target time is reached. Stored status remains planned/in-progress; clients must not submit overdue. Past target dates are permitted to represent delayed stages. Evidence is text, not file upload or public storage.

## Integration contracts and limitations

The existing `ManufacturingOrder`, `Sample` and `Milestone` models are reused. GORM AutoMigrate adds `requires_sample_approval` to milestones (default false). No order generation, sample approval workflow, delivery workflow or shared auth changes are included. Feature 3.5 must set both confirmation flags and the agreed in-production status. Feature 4.1 must supply the authoritative sample-requirement rule (the current schema has no order-level requirement flag). For now manufacturers specify whether a stage needs approval at creation; such stages cannot advance unless the latest sample for the order is approved. This is not an independently authoritative determination of which stages need samples. Confirm requirement semantics with the Feature 4.1 owner. Relevant order lifecycle/sample writes must acquire the same manufacturing order row lock before changing state, as 4.2 does; cross-feature concurrency must be checked after integration. Frontend authentication is still a shared dependency.

## Testing

Use a dedicated local PostgreSQL database, never production. Set `TEST_DATABASE_URL` and run `go test ./internal/handlers -run '^TestProductionMilestonesAPI$' -count=1 -v` and `go test ./internal/services -run '^TestMilestoneRules$' -count=1 -v`. The API test creates fixtures inside a rolled-back transaction and uses the existing migration. Run the full suite, vet and build before pushing.
