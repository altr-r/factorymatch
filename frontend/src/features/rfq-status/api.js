import { request } from '../../services/api.js'

export async function requestRFQStatus({ rfqId, accessToken, action = 'status', signal, baseUrl }) {
  if (!accessToken) throw new Error('Sign in as the RFQ owner to continue.')
  if (!/^[1-9]\d*$/.test(String(rfqId))) throw new Error('Invalid RFQ ID.')
  if (!['status', 'close', 'cancel'].includes(action)) throw new Error('Invalid RFQ action.')
  const data = await request(`/api/rfqs/${rfqId}/${action}`, {
    method: action === 'status' ? 'GET' : 'PATCH',
    accessToken, baseUrl,
    signal,
  })
  if (!data || typeof data.status !== 'string') throw new Error('Unexpected RFQ status response.')
  return data
}
