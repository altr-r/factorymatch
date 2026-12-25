# 4.4 Delivery and Acceptance

Delivery records are associated with manufacturing orders. Manufacturers
dispatch parcels only after both order parties confirm and the order is
`in-production`.

Set `STEADFAST_API_KEY`, `STEADFAST_SECRET_KEY`, and optionally
`STEADFAST_BASE_URL` in the server environment. Set
`STEADFAST_WEBHOOK_TOKEN` to enable HMAC-verifiable delivery status webhooks.
Credentials are never returned by FactoryMatch APIs or used in frontend code.

The backend creates `POST /create_order` parcels through Steadfast and stores
the returned consignment/tracking identifiers. Tracking can be refreshed
through `GET /status_by_invoice/{invoice}`. Webhook delivery-status events
are verified from the raw body with HMAC-SHA256 and deduplicated by
`Idempotency-Key`.

Buyer acceptance is cumulative. Full acceptance accepts all still-unaccepted
quantity on that delivery; partial acceptance accepts an explicit quantity;
reported issues require notes and accept no quantity. Outstanding quantity is
the order quantity minus cumulative accepted quantity.
