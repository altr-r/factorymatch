import { request } from '../../services/api.js'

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

export async function listMilestones(orderId, options) {
  const data = await request(`/api/orders/${id(orderId)}/milestones`, options)
  if (!Array.isArray(data)) throw new Error('Unexpected milestone list.')
  return data
}

export function saveMilestone(orderId, milestoneId, body, options) {
  const path = `/api/orders/${id(orderId)}/milestones`
  return request(milestoneId ? `${path}/${id(milestoneId)}` : path, {
    ...options, method: milestoneId ? 'PATCH' : 'POST', body,
  })
}
