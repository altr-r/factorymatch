import { request } from '../../services/api.js'

export function generateAIPlan(requirements) {
  return request('/api/buyer/ai-assistant', {
    method: 'POST',
    body: requirements,
  })
}
