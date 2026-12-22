// 3.5 Manufacturing Order and 4.1 Sample Approval API calls.
import { request, requestForm } from '../../services/api.js'

function id(value) {
  if (!/^[1-9]\d*$/.test(String(value))) throw new Error('Invalid record ID.')
  return value
}

export async function listOrders(options) {
  const data = await request('/api/production/orders', options)
  if (!Array.isArray(data)) throw new Error('Unexpected order list.')
  return data
}

export function getOrder(orderId, options) {
  return request(`/api/orders/${id(orderId)}`, options)
}

export function confirmOrder(orderId) {
  return request(`/api/orders/${id(orderId)}/confirm`, { method: 'PATCH' })
}

export function listOrderSampleHistory(orderId, options) {
  return request(`/api/orders/${id(orderId)}/samples/history`, options)
}

export function submitOrderSample(orderId, formData) {
  return requestForm(`/api/orders/${id(orderId)}/samples`, formData)
}

export function reviewOrderSample(orderId, sampleId, body, options) {
  return request(`/api/orders/${id(orderId)}/samples/${id(sampleId)}`, {
    ...options, body, method: 'PATCH',
  })
}

export function getSamplePhotoDownloadUrl(orderId, sampleId, photoId) {
  return request(`/api/orders/${id(orderId)}/samples/${id(sampleId)}/photos/${id(photoId)}/download-url`)
}
