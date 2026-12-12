// Feature-local adapter until the team's shared API client is available.
export async function requestRFQStatus({ rfqId, accessToken, action = 'status', signal, baseUrl = import.meta.env.VITE_API_URL }) {
  if (!accessToken) throw new Error('Sign in as the RFQ owner to continue.')
  if (!/^[1-9]\d*$/.test(String(rfqId))) throw new Error('Invalid RFQ ID.')
  if (!['status', 'close', 'cancel'].includes(action)) throw new Error('Invalid RFQ action.')
  if (!baseUrl) throw new Error('VITE_API_URL is not configured.')
  const response = await fetch(`${baseUrl.replace(/\/$/, '')}/api/rfqs/${rfqId}/${action}`, {
    method: action === 'status' ? 'GET' : 'PATCH',
    headers: { Authorization: `Bearer ${accessToken}` },
    signal,
  })
  const data = await response.json().catch(() => null)
  if (!response.ok) throw new Error(data?.error || `Request failed (${response.status}).`)
  if (!data || typeof data.status !== 'string') throw new Error('Unexpected RFQ status response.')
  return data
}
