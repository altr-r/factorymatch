// 1.2 Manufacturer Workshop Profile API calls.
import { API_BASE_URL, request } from '../../services/api.js'

export function getMyWorkshop() {
  return request("/api/manufacturer/workshop");
}

export function saveWorkshop(workshop, body) {
  return request(workshop ? `/api/workshops/${workshop.id}` : '/api/workshops', {
    method: workshop ? 'PUT' : 'POST',
    body,
  })
}

export function getPublicWorkshop(id, options) {
  return request(`/api/workshops/${id}/public`, options)
}

export function listMyWorkshopPhotos(options) {
  return request('/api/manufacturer/workshop/photos', options)
}

export function deleteWorkshopPhoto(workshopId, photoId) {
  return request(`/api/workshops/${workshopId}/photos/${photoId}`, { method: 'DELETE' })
}

export function getWorkshopPhotoViewUrl(workshopId, photoId, options) {
  return request(`/api/workshops/${workshopId}/photos/${photoId}/view-url`, options)
}

export async function uploadWorkshopPhoto(workshopId, file, caption) {
  const body = new FormData()
  body.append('photo', file)
  body.append('caption', caption)
  const response = await fetch(`${API_BASE_URL}/api/workshops/${workshopId}/photos`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${localStorage.getItem('token') || ''}` },
    body,
  })
  const payload = await response.json().catch(() => null)
  if (!response.ok) throw new Error(payload?.error || `Photo upload failed (${response.status})`)
  return payload
}
