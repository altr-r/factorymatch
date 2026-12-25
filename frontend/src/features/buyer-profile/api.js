// 1.1 Buyer Organization Profile API calls.
import { request } from '../../services/api.js'

export async function getBuyerProfile(options) {
  try {
    return await request('/api/buyer/profile', options)
  } catch (error) {
    if (error.status === 404) return null
    throw error
  }
}

export function saveBuyerProfile(profile, body) {
  return request('/api/buyer/profile', {
    method: profile ? 'PUT' : 'POST',
    body,
  })
}
