import { request } from '../../services/api.js'

export const buyerRFQKey = (buyerId, rfqId) => ['buyer-rfq', buyerId, String(rfqId)]
export const buyerRFQsKey = (buyerId) => ['buyer-rfqs', buyerId]

export function getBuyerRFQ(rfqId, signal) {
  return request(`/api/buyer/rfqs/${rfqId}`, { signal })
}

export function listBuyerRFQs(signal) {
  return request('/api/buyer/rfqs', { signal })
}

export function saveBuyerRFQ(rfqId, body) {
  return request(rfqId ? `/api/buyer/rfqs/${rfqId}` : '/api/buyer/rfqs', {
    method: rfqId ? 'PUT' : 'POST', body,
  })
}

export function publishBuyerRFQ(rfqId) {
  return request(`/api/buyer/rfqs/${rfqId}/publish`, { method: 'POST' })
}
