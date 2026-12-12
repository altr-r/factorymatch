# Supplier award UI (3.4)

Buyer: `/rfqs/:id/quotations/compare` displays the latest offers and a confirmed selection action. RFQ detail links to this page. Manufacturer: `/rfqs/:id` displays only that account's outcome via GET award, never the buyer comparison API. A 404 is deliberately ambiguous for missing awards and inaccessible RFQs. The server remains authoritative for eligibility and access. After selection, invalidate RFQ status, comparison and award queries. The email summary reports provider acceptance, not inbox delivery. No automatic mutation retry is enabled.

Shared AuthContext must supply `user`, `token` and `loading` as agreed with C.1; no fake authentication or embedded credentials are included. The feature-local adapter uses VITE_API_URL until the shared API client is ready. Quotation submission/revision and order generation remain separate features. Local preview files are not production routes and must stay outside commits.
