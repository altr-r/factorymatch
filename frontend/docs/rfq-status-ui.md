# Feature 2.5 — RFQ status UI

The buyer panel is mounted on `/rfqs/:id` and uses the existing design tokens
and TanStack Query. It supports status, deadline, quotation window, manual
refresh, 30-second revalidation, close/cancel confirmations and error states.
The server remains the authorization and status-transition boundary.

## Shared integration pending

AuthContext and ProtectedRoute remain placeholders; the shared API wrapper
attaches the localStorage token and backend endpoints remain the authorization
boundary. RFQDetailPage mounts matching/invitations, clarification conversations,
and this status panel. When the C.1 auth flow is connected, converge the feature
components on the shared user/token context and clear TanStack Query caches on
logout or session replacement.

The actual RFQ detail page requires real auth. A separate, local-only preview
can test this component against the test server without changing the shared auth
code. Never commit local preview files or access tokens.

The deadline window is a readout, not proof of a supplier's invitation or
submission eligibility. Actual quotation write handlers (3.1 and 3.2) must
call the backend validation in their locked transactions as described in
backend/docs/rfq-status.md.

Run `npm run lint` and `npm run build` from frontend/ before committing.
