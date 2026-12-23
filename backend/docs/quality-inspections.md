# 4.3 Quality Inspection Records

## Access and record lifecycle

All endpoints require an active buyer or manufacturer account. The buyer must own the order; a manufacturer must own the workshop assigned to it. Other accounts, including administrators, do not gain access through these routes. Inspections are retained as order history and are not editable or deletable through the API.

- `GET /api/orders/{id}/inspections`: list inspection records, photographs, issues, and issue events for an authorized order participant.
- `POST /api/orders/{id}/inspections`: create an inspection using multipart fields `checklist`, `results`, optional `issue_notes`, and optional repeated `photos` fields. Creates an `open` issue when issue notes are supplied.
- `GET /api/orders/{id}/inspections/{inspectionId}/photos/{photoId}/view-url`: return a short-lived private photo URL after rechecking order, inspection, and photo ownership.
- `POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/flag`: buyer only. JSON: required `comment`. Transitions `open` to `under-review`.
- `POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/resolve`: assigned manufacturer only. JSON: required `resolution`. Transitions `under-review` to `resolved`.
- `POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/close`: buyer only. JSON: optional `comment`. Transitions `resolved` to `closed`.

Checklist and measured results are participant-entered text, each limited to 10,000 characters. Issue notes, comments, and resolutions are limited to 2,000 characters. At most five JPEG, PNG, or WebP photos may be attached; each is limited to 10 MB. Content is sniffed from uploaded bytes and the filename extension must match. Private Cloudinary identifiers are not returned to clients.

Issue status changes are committed with append-only events containing the actor, action, transition, comment or resolution, and timestamp. The current resolution is also exposed on the issue. Invalid transitions return 409. The order participant scope is checked before reads and again within the transaction for writes.

The records contain participant-submitted information. They do not represent formal certification, compliance, or independent verification of product quality.

## Storage and migration

`Inspection` remains the parent table and is associated with the manufacturing order. `InspectionPhoto`, `QualityIssue`, and `QualityIssueEvent` store private attachment metadata, issue state, and immutable status history. Database constraints prevent deleting parent inspection/issue records while child records exist and constrain current issue statuses.

The original inspection columns remain available for compatibility. `PhotoURLs`, `Status`, and `Resolution` are not used by the new API; photo assets are stored in the attachment table, and issue status/resolution live on issue records and events.

## Verification

Use a disposable PostgreSQL test database whose name includes `test`. Run:

```powershell
go test ./internal/services ./internal/handlers -run 'Test(ValidateInspectionContent|ValidateQualityIssueTransition|QualityInspectionAPI)$' -count=1 -v
```

The handler test uses a fake storage boundary; it does not make external Cloudinary requests.
