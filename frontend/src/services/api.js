const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

async function request(path, { method = 'GET', body } = {}) {
  const headers = {}
  const token = localStorage.getItem('token')
  if (token) headers.Authorization = `Bearer ${token}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  const response = await fetch(`${API_BASE_URL}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (response.status === 204) return null

  const text = await response.text()
  let payload = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = null
    }
  }
  if (!response.ok) {
    const error = new Error(payload?.error || `Request failed (${response.status})`)
    error.status = response.status
    throw error
  }
  return payload
}

export function getMyWorkshop() {
  return request('/api/manufacturer/workshop')
}

export function listCapabilities(workshopId) {
  return request(`/api/workshops/${workshopId}/capabilities`)
}

export function createCapability(workshopId, capability) {
  return request(`/api/workshops/${workshopId}/capabilities`, {
    method: 'POST',
    body: capability,
  })
}

export function updateCapability(workshopId, capabilityId, capability) {
  return request(`/api/workshops/${workshopId}/capabilities/${capabilityId}`, {
    method: 'PUT',
    body: capability,
  })
}

export function deleteCapability(workshopId, capabilityId) {
  return request(`/api/workshops/${workshopId}/capabilities/${capabilityId}`, {
    method: 'DELETE',
  })
}

export function getCurrentUser() {
  return request('/api/auth/me')
}

export function getRFQMatches(rfqId, district = '') {
  const query = district ? `?district=${encodeURIComponent(district)}` : ''
  return request(`/api/buyer/rfqs/${rfqId}/matches${query}`)
}

export function getBuyerRFQInvitations(rfqId) {
  return request(`/api/buyer/rfqs/${rfqId}/invitations`)
}

export function createRFQInvitations(rfqId, workshopIds, district = '') {
  return request(`/api/buyer/rfqs/${rfqId}/invitations`, {
    method: 'POST',
    body: { workshop_ids: workshopIds, district },
  })
}

export function listManufacturerInvitations() {
  return request('/api/manufacturer/invitations')
}

export function respondToRFQInvitation(invitationId, status) {
  return request(`/api/manufacturer/invitations/${invitationId}`, {
    method: 'PATCH',
    body: { status },
  })
}

export function getBuyerRFQClarifications(rfqId) {
  return request(`/api/buyer/rfqs/${rfqId}/clarifications`)
}

export function createBuyerRFQClarification(rfqId, invitationId, message) {
  return request(`/api/buyer/rfqs/${rfqId}/invitations/${invitationId}/clarifications`, {
    method: 'POST',
    body: { message },
  })
}

export function getManufacturerClarificationThread(invitationId) {
  return request(`/api/manufacturer/invitations/${invitationId}/clarifications`)
}

export function createManufacturerClarification(invitationId, message) {
  return request(`/api/manufacturer/invitations/${invitationId}/clarifications`, {
    method: 'POST',
    body: { message },
  })
}
