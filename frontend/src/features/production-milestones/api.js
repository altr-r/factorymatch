async function request(path, { accessToken, baseUrl = import.meta.env.VITE_API_URL, method = 'GET', body, signal }) {
  if (!accessToken) throw new Error('Sign in to continue.')
  if (!baseUrl) throw new Error('VITE_API_URL is not configured.')
  const response = await fetch(`${baseUrl.replace(/\/$/, '')}${path}`, {
    method, signal,
    headers: { Authorization: `Bearer ${accessToken}`, ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data = await response.json().catch(() => null)
  if (!response.ok) throw new Error(data?.error || `Request failed (${response.status}).`)
  if (data === null) throw new Error('Unexpected empty response.')
  return data
}

function id(value) {
  if (!/^[1-9]\d*$/.test(String(value))) throw new Error('Invalid record ID.')
  return value
}

export async function listOrders(options) {
  const data = await request('/api/production/orders', options)
  if (!Array.isArray(data)) throw new Error('Unexpected order list.')
  return data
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
