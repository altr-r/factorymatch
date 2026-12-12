# Feature 2.5 — RFQ status and deadline management (backend phase)

Base: `a751d3e7e1dc9886d1e6562f04efa8b754947fcd`.

## API

All three endpoints require a Bearer JWT for an active buyer who owns the RFQ.

| Method | Route | Action |
| --- | --- | --- |
| GET | `/api/rfqs/{id}/status` | Read status, deadline, deadline_passed, accepting_quotations and updated_at |
| PATCH | `/api/rfqs/{id}/close` | Close an open RFQ |
| PATCH | `/api/rfqs/{id}/cancel` | Cancel a draft, open or closed RFQ |

PATCH requests do not need a body. Success is HTTP 200. Invalid IDs return
400; missing/invalid credentials return 401; wrong roles or inactive buyers
return 403; missing or other buyers' RFQs return 404; invalid transitions return
409. Database errors are handled without exposing SQL details.

Closing an already closed RFQ and cancelling an already cancelled RFQ are
idempotent. Awarded and cancelled RFQs cannot be reopened by this feature.
Publishing is owned by 2.1; awarding by 3.4. Cancelling a closed RFQ is a proposed
policy to confirm with the team. RFQ history is preserved by updating the
existing row rather than deleting it; this does not add a status-event audit log.

A deadline is exclusive. At the exact deadline, quotation acceptance becomes
false even if the stored status is still `open`. No background scheduler or
automatic status change is introduced. A zero/missing deadline fails closed.

## Required coordination with 3.1 / 3.2 / 3.4

The archive does not contain the quotation submission or revision handlers.
Consequently, deadline validation is implemented as a reusable service rule,
not yet connected to an actual quotation write endpoint. Both 3.1 and 3.2 must
call it inside their write transaction, after acquiring the same RFQ row lock
used by the status handlers, and before inserting/updating quotation rows:

```go
// Inside a GORM transaction, after obtaining the RFQ ID and verifying the
// caller's workshop and invitation permissions (3.1/3.2 responsibility).
var rfq models.RFQ
if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&rfq, rfqID).Error; err != nil {
    return err
}
if err := services.ValidateQuotationWindow(rfq, time.Now()); err != nil {
    return err // map the window error to HTTP 409 outside the transaction
}
// Write the quotation/revision here, using tx, not the outer DB handle.
```

3.4 must also lock the same RFQ row, validate eligibility, and record the award
and RFQ status atomically. This prevents races with close/cancel and quotation
writes when all participating handlers follow the shared locking contract.

The existing frontend AuthContext remains a placeholder. The RFQ status panel
and 2.4 clarification panels use the shared fetch API wrapper and TanStack
Query; backend role and ownership checks remain authoritative. The status read
response is buyer-only; `accepting_quotations` represents the RFQ window, not a
particular supplier's eligibility or invitation status.

Feature 2.4 clarification writes lock the invitation and then the RFQ row,
validate the same open, pre-deadline quotation window, and preserve read access
to the conversation after that window closes.

## Verification

From `backend/`:

```sh
go test ./internal/services -run 'TestValidateRFQStatusChange|TestValidateQuotationWindow' -v
go test ./internal/handlers -run TestRFQStatusPreflight -v
go vet ./...
go test ./...
go build ./...
```

`TestRFQStatusAPI` uses an already migrated dedicated PostgreSQL test database
specified by `TEST_DATABASE_URL`. The test creates fixtures inside a transaction
and rolls them back. Without that environment variable the test is skipped.
Do not point it at production. The repository's existing search integration
suite also uses `TEST_DATABASE_URL`.
