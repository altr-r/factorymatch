# SteadFast Courier API v1 & Webhook Master Integration Specification

* **Base URL**: `https://packzy.com`
* **Merchant Portal**: [SteadFast Dashboard](https://steadfast.com.bd "Steadfast Courier Merchant Portal")
* **Official Reference**: [SteadFast Postman Docs](https://getpostman.com "SteadFast API Postman Documentation")

---

## 1. Authentication, Headers & Rate Limits

Include these headers on **every authenticated request**:
```http
Api-Key: <YOUR_STEADFAST_API_KEY>
Secret-Key: <YOUR_STEADFAST_SECRET_KEY>
Content-Type: application/json
Accept: application/json
```

* **Rate Limits**:
  * `POST /create_order` & bulk creation: **6,000 requests/minute**
  * All other endpoints: **1,000 requests/minute**
* **Caching**: Status endpoints cache responses for **60 seconds**. Always use Webhooks for real-time updates rather than frequent polling.
* **Error Handling**: Validation failures return HTTP `400` or `422` with an `errors` object:
  ```json
  {
    "status": 422,
    "errors": {
      "invoice": ["The invoice has already been taken."],
      "recipient_phone": ["The recipient phone must be 11 digits."]
    }
  }
  ```

---

## 2. Order Creation Endpoints

### A. Single Order Creation
* **Endpoint**: `POST /create_order`
* **Request Schema**:
  * `invoice` *(string, required)*: Unique order ID (alphanumeric, `-`, `_`). Must never repeat.
  * `recipient_name` *(string, required)*: Customer name (max 100 chars).
  * `recipient_phone` *(string, required)*: Exact 11-digit Bangladeshi mobile number (e.g., `01711000000`).
  * `recipient_address` *(string, required)*: Full delivery address (max 250 chars).
  * `cod_amount` *(number, required)*: Cash-on-delivery amount in BDT (`0` for prepaid orders).
  * `alternative_phone` *(string, optional)*: Secondary 11-digit phone number.
  * `recipient_email` *(string, optional)*: Customer email.
  * `note` *(string, optional)*: Delivery instructions (max 480 chars).
  * `item_description` *(string, optional)*: Summary of items inside the parcel.
  * `total_lot` *(integer, optional)*: Total item/box count in this consignment.
  * `delivery_type` *(integer, optional)*: `0` = Regular Home Delivery (default), `1` = Hub/Point Pickup.

**Sample Request:**
```json
{
  "invoice": "ORD-2026-9001",
  "recipient_name": "Arif Rahman",
  "recipient_phone": "01711000000",
  "alternative_phone": "01811000000",
  "recipient_email": "arif@example.com",
  "recipient_address": "House 12, Road 5, Sector 7, Uttara, Dhaka",
  "cod_amount": 1250,
  "note": "Call before arriving",
  "item_description": "1x Cotton Panjabi (Size L)",
  "total_lot": 1,
  "delivery_type": 0
}
```

**Sample Success Response (`200 OK`):**
```json
{
  "status": 200,
  "message": "Consignment has been created successfully.",
  "consignment": {
    "consignment_id": 1424107,
    "invoice": "ORD-2026-9001",
    "tracking_code": "15BAEB8A",
    "recipient_name": "Arif Rahman",
    "recipient_phone": "01711000000",
    "recipient_address": "House 12, Road 5, Sector 7, Uttara, Dhaka",
    "cod_amount": 1250,
    "status": "in_review",
    "note": "Call before arriving",
    "created_at": "2026-12-24T04:59:00.000000Z",
    "updated_at": "2026-12-24T04:59:00.000000Z"
  }
}
```
*(Agent Note: Persist `consignment.consignment_id` and `consignment.tracking_code` against the local order record immediately.)*

### B. Bulk Order Creation
* **Endpoint**: `POST /create_order/bulk-order` (or `POST /create_order/bulk-order/extended` for item-level validation details)
* **Limit**: Maximum **500 orders** per request.
* **Request Schema**:
```json
{
  "data": [
    {
      "invoice": "ORD-2026-9002",
      "recipient_name": "Nusrat Jahan",
      "recipient_phone": "01911000000",
      "recipient_address": "Flat 4B, Dhanmondi 27, Dhaka",
      "cod_amount": 850,
      "note": "Fragile"
    }
  ]
}
```
* **Response Schema**: Returns a `data` array containing each order with its generated `consignment_id`, `tracking_code`, and `status` (`"success"` or `"error"`).

---

## 3. Delivery Status & Tracking Endpoints

* `GET /status_by_cid/{consignment_id}` — Lookup status by SteadFast consignment ID.
* `GET /status_by_invoice/{invoice}` — Lookup status by merchant invoice ID.
* `GET /status_by_trackingcode/{tracking_code}` — Lookup status by tracking code.
* `GET /status_with_return_status_by_cid/{consignment_id}` — Lookup delivery status plus return transit details.
* `GET /trackings_by_invoice/{invoice}` — Retrieve chronological hub scan history.

**Sample Status Response (`200 OK`):**
```json
{
  "status": 200,
  "delivery_status": "in_review"
}
```

### Complete `delivery_status` Enum Reference
* **Active / Pre-Delivery**:
  * `in_review`: Consignment created; awaiting courier review/pickup.
  * `pending`: Picked up and in active transit.
  * `hold`: Delivery temporarily held at destination hub.
* **Pending Admin Settlement (Await Finalization)**:
  * `delivered_approval_pending`
  * `partial_delivered_approval_pending`
  * `cancelled_approval_pending`
  * `unknown_approval_pending`
* **Terminal / Finalized States (Ledger Settled)**:
  * `delivered`: Delivered in full; COD credited to merchant balance.
  * `partial_delivered`: Partially delivered; adjusted COD credited.
  * `cancelled`: Delivery failed/cancelled; parcel scheduled for return to merchant.
  * `unknown`: Unresolved status; contact support/KAM.

---

## 4. Return Requests & Pickup Scheduling

### A. Create Return Request
* **Endpoint**: `POST /create_return_request`
* **Request Schema** (provide one identifier: `consignment_id`, `invoice`, or `tracking_code`):
```json
{
  "consignment_id": 1424107,
  "reason": "Customer requested cancellation before delivery"
}
```
* **Sample Response (`200 OK`)**:
```json
{
  "id": 512,
  "user_id": 1024,
  "consignment_id": 1424107,
  "reason": "Customer requested cancellation before delivery",
  "status": "pending",
  "created_at": "2026-12-24T06:00:00.000000Z",
  "updated_at": "2026-12-24T06:00:00.000000Z"
}
```
* **Related Return Endpoints**:
  * `GET /get_return_requests` — Paginated list (10 per page).
  * `GET /get_return_request/{id}` — Single return request details.

### B. Create Pickup Request
* **Endpoint**: `POST /create_pickup_request`
* **Request Schema**:
```json
{
  "pickup_address": "House 12, Road 5, Sector 7, Uttara, Dhaka",
  "pickup_phone": "01711000000",
  "estimated_parcel": 15,
  "note": "Pickup after 4 PM"
}
```

---

## 5. Balance, Payments & Utility Endpoints

* `GET /get_balance` — Returns current available merchant balance:
  ```json
  {
    "status": 200,
    "current_balance": 45250
  }
  ```
* `GET /payments` & `GET /payments/{payment_id}` — List payout statements (10/page) or view single payout breakdown.
* `GET /parcel_states` & `GET /parcel_states/{state}` — Aggregate parcel counts and COD amounts grouped by status.
* `GET /stats` — Date-range delivery and COD analytics.
* `GET /police_stations` — Full list of supported districts and police stations (thanas).
* `GET /fraud_check/score/{phone}` — Check customer delivery vs. return ratio across SteadFast network.
* `GET /ping` — Public health check (no auth headers required).

---

## 6. Webhook Integration Specification

### Merchant Configuration
1. Create a public **HTTPS POST** route (e.g., `POST /api/webhooks/steadfast`).
2. Configure the callback URL and Bearer token inside **SteadFast Merchant Portal → Developer API / Webhook Settings** (or via your Key Account Manager).

### Incoming Request Headers
```http
Content-Type: application/json
Authorization: Bearer <YOUR_CONFIGURED_WEBHOOK_TOKEN>
```

### Event Payload 1: `delivery_status`
Triggered whenever parcel delivery status, COD amount, or delivery fee updates:
```json
{
  "notification_type": "delivery_status",
  "consignment_id": 1424107,
  "invoice": "ORD-2026-9001",
  "cod_amount": 1250,
  "status": "delivered",
  "delivery_charge": 60,
  "tracking_message": "Delivered to recipient",
  "updated_at": "2026-12-24 16:45:12"
}
```

### Event Payload 2: `tracking_update`
Triggered when a parcel reaches a new sorting hub or rider scan milestone:
```json
{
  "notification_type": "tracking_update",
  "consignment_id": 1424107,
  "invoice": "ORD-2026-9001",
  "tracking_message": "Parcel reached Uttara Hub",
  "updated_at": "2026-12-24 11:20:05"
}
```

### Required Webhook Handler Logic (For AI Agent Implementation)
1. **Authenticate**: Compare `Authorization` header against `Bearer ${STEADFAST_WEBHOOK_TOKEN}` using timing-safe comparison; reject mismatches with HTTP `401`.
2. **Acknowledge Fast**: Respond immediately with HTTP `200 OK` and `{"status": "success"}` (timeout thresholds are strict).
3. **Idempotency**: Hash `(consignment_id + notification_type + status + updated_at)` and store processed event keys so retries never duplicate tracking logs or double-credit financial ledgers.
4. **State Mapping**:
   * Map `delivery_status` events to your internal order status table and record `delivery_charge`.
   * Append `tracking_update` messages to an `order_tracking_logs` table.
5. **Fallback Cron Job**: Schedule a daily/6-hourly background worker to query `GET /status_by_invoice/{invoice}` for any orders still in non-terminal states (`in_review`, `pending`, `hold`, `*_approval_pending`).
