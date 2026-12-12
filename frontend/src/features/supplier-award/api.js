export async function requestAward({ rfqId, accessToken, action = 'award', quotationId, signal, baseUrl = import.meta.env.VITE_API_URL }) {
  if (!accessToken) throw new Error('Sign in to continue.')
  if (!/^[1-9]\d*$/.test(String(rfqId))) throw new Error('Invalid RFQ ID.')
  if (!baseUrl) throw new Error('VITE_API_URL is not configured.')
  const paths = { award: 'award', compare: 'quotations/compare', select: 'award' }
  if (!Object.hasOwn(paths, action)) throw new Error('Invalid award action.')
  const selecting = action === 'select'
  if (selecting && (!Number.isSafeInteger(quotationId) || quotationId < 1)) throw new Error('Select a valid quotation.')
  const response = await fetch(`${baseUrl.replace(/\/$/, '')}/api/rfqs/${rfqId}/${paths[action]}`, {
    method: selecting ? 'POST' : 'GET',
    headers: { Authorization: `Bearer ${accessToken}`, ...(selecting ? { 'Content-Type': 'application/json' } : {}) },
    ...(selecting ? { body: JSON.stringify({ quotation_id: quotationId }) } : {}),
    signal,
  })
  const data = await response.json().catch(() => null)
  if (!response.ok) {
    const error = new Error(data?.error || `Request failed (${response.status}).`)
    error.status = response.status
    throw error
  }
  if (!data || (action === 'compare' ? !Array.isArray(data.quotations) : !['awarded', 'selected', 'not_selected'].includes(data.outcome))) throw new Error('Unexpected supplier award response.')
  return data
}
