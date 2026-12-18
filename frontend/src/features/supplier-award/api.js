import { request } from '../../services/api.js'

export async function requestAward({ rfqId, accessToken, action = 'award', quotationId, sampleRequired, signal, baseUrl }) {
  if (!accessToken) throw new Error('Sign in to continue.')
  if (!/^[1-9]\d*$/.test(String(rfqId))) throw new Error('Invalid RFQ ID.')
  const paths = { award: 'award', compare: 'quotations/compare', select: 'award' }
  if (!Object.hasOwn(paths, action)) throw new Error('Invalid award action.')
  const selecting = action === 'select'
  if (selecting && (!Number.isSafeInteger(quotationId) || quotationId < 1)) throw new Error('Select a valid quotation.')
  const data = await request(`/api/rfqs/${rfqId}/${paths[action]}`, {
    method: selecting ? 'POST' : 'GET',
    body: selecting ? { quotation_id: quotationId, sample_required: Boolean(sampleRequired) } : undefined,
    accessToken, baseUrl, signal,
  })
  if (!data || (action === 'compare' ? !Array.isArray(data.quotations) : !['awarded', 'selected', 'not_selected'].includes(data.outcome))) throw new Error('Unexpected supplier award response.')
  return data
}
