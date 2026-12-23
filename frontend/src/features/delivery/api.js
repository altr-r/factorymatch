import { request } from '../../services/api.js'

function id(value) {
  if (!/^[1-9]\d*$/.test(String(value))) throw new Error('Invalid record ID.')
  return value
}

export function listDeliveries(orderId, options) {
  return request(`/api/orders/${id(orderId)}/deliveries`, options)
}

export function createDelivery(orderId, body, options) {
  return request(`/api/orders/${id(orderId)}/deliveries`, {
    ...options,
    method: 'POST',
    body,
  })
}

export function refreshDelivery(orderId, deliveryId, options) {
  return request(`/api/orders/${id(orderId)}/deliveries/${id(deliveryId)}/refresh`, {
    ...options,
    method: 'POST',
  })
}

export function acceptDelivery(orderId, deliveryId, body, options) {
  return request(`/api/orders/${id(orderId)}/deliveries/${id(deliveryId)}/accept`, {
    ...options,
    method: 'POST',
    body,
  })
}
