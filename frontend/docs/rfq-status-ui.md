# Feature 2.5 — RFQ status UI

The buyer panel is mounted on `/rfqs/:id` and uses the existing design tokens
and TanStack Query. It supports status, deadline, quotation window, manual
refresh, 30-second revalidation, close/cancel confirmations and error states.
The server remains the authorization and status-transition boundary.

## Shared integration pending

At base commit a751d3e, AuthContext, ProtectedRoute and the shared API client
are placeholders. No shared auth implementation or other feature is replaced.
The proposed integration contract is `useAuth()` returning `user` (id, role),
`token` (Bearer access token), and `loading`. Coordinate with the C.1 owner;
if their final contract differs, adapt RFQDetailPage and the feature-local API
adapter. On logout or session replacement, the shared auth owner should clear
TanStack Query caches. Once shared API and RFQ-history query keys are finalized,
reuse the shared request function and invalidate the applicable history queries.

The actual RFQ detail page requires real auth. A separate, local-only preview
can test this component against the test server without changing the shared auth
code. Never commit local preview files or access tokens.

The deadline window is a readout, not proof of a supplier's invitation or
submission eligibility. Actual quotation write handlers (3.1 and 3.2) must
call the backend validation in their locked transactions as described in
backend/docs/rfq-status.md.

Run `npm run lint` and `npm run build` from frontend/ before committing.
