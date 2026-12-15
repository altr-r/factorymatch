import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { requestRFQStatus } from './api.js'
import { buyerRFQKey, buyerRFQsKey } from './rfqQueries.js'

const statusStyles = {
  draft: 'bg-slate-100 text-slate-700',
  open: 'bg-blue-50 text-blue-800',
  closed: 'bg-slate-100 text-slate-700',
  awarded: 'bg-emerald-50 text-emerald-800',
  cancelled: 'bg-red-50 text-red-800',
}

function formatDate(value) {
  const date = new Date(value)
  return value && Number.isFinite(date.getTime()) && date.getUTCFullYear() > 1
    ? date.toLocaleString()
    : 'Not set'
}

// Render only for a signed-in buyer. The API independently checks ownership.
export default function RFQStatusPanel({ rfqId, accessToken, buyerId, baseUrl }) {
  const queryClient = useQueryClient()
  const queryKey = ['rfq-status', buyerId, String(rfqId), baseUrl || 'configured']
  const ready = Boolean(accessToken && buyerId && /^[1-9]\d*$/.test(String(rfqId)))
  const query = useQuery({
    queryKey,
    queryFn: ({ signal }) => requestRFQStatus({ rfqId, accessToken, baseUrl, signal }),
    enabled: ready,
    retry: false,
    refetchInterval: 30_000,
  })
  const mutation = useMutation({
    mutationFn: (action) => requestRFQStatus({ rfqId, accessToken, baseUrl, action }),
    onSuccess: async (data) => {
      queryClient.setQueryData(queryKey, data)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: buyerRFQKey(buyerId, rfqId) }),
        queryClient.invalidateQueries({ queryKey: buyerRFQsKey(buyerId) }),
        queryClient.invalidateQueries({ queryKey: ['rfq-matches', buyerId, rfqId] }),
      ])
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  })
  const data = query.data
  const busy = mutation.isPending || query.isFetching
  function changeStatus(action) {
    const message = action === 'close'
      ? 'Close this RFQ? New quotations will no longer be accepted.'
      : 'Cancel this RFQ? This action cannot be undone.'
    if (window.confirm(message)) mutation.mutate(action)
  }

  return (
    <section aria-label="RFQ status and deadline management" className="mt-8 rounded-2xl border border-line bg-white p-6 sm:p-8">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-sm font-semibold text-brand-dark">Feature 2.5 · RFQ #{rfqId}</p>
          <h2 className="mt-2 text-2xl font-semibold text-navy">Status and deadline</h2>
          <p className="mt-2 text-sm text-muted">Manage whether this request is open to new quotations.</p>
        </div>
        {ready && <button type="button" className="btn btn-secondary disabled:opacity-50" disabled={busy} onClick={() => query.refetch()}>Refresh</button>}
      </div>
      {!ready && <p className="mt-5 text-muted">A valid RFQ and an authenticated buyer session are required.</p>}
      {ready && query.isPending && <p className="mt-5 text-muted" role="status">Loading RFQ status…</p>}
      {ready && query.isError && <p className="mt-5 rounded-lg bg-red-50 p-3 text-red-800" role="alert">{query.error.message}</p>}
      {ready && data && !query.isError && (
        <>
          <dl className="mt-6 grid gap-4 sm:grid-cols-2">
            <div className="rounded-xl bg-cloud p-4">
              <dt className="text-sm font-medium text-muted">Current status</dt>
              <dd className={`mt-2 inline-flex rounded-full px-3 py-1 text-sm font-semibold capitalize ${statusStyles[data.status] || 'bg-slate-100 text-slate-700'}`}>{data.status}</dd>
            </div>
            <div className="rounded-xl bg-cloud p-4">
              <dt className="text-sm font-medium text-muted">Quotation deadline</dt>
              <dd className="mt-2 font-semibold text-navy">{formatDate(data.deadline)}</dd>
              {data.deadline_passed && <p className="mt-1 text-sm font-medium text-warning">Deadline passed</p>}
            </div>
            <div className="rounded-xl bg-cloud p-4">
              <dt className="text-sm font-medium text-muted">Quotation window</dt>
              <dd className={`mt-2 font-semibold ${data.accepting_quotations ? 'text-success' : 'text-warning'}`}>{data.accepting_quotations ? 'Accepting quotations' : 'Not accepting quotations'}</dd>
            </div>
            <div className="rounded-xl bg-cloud p-4">
              <dt className="text-sm font-medium text-muted">Last updated</dt>
              <dd className="mt-2 font-semibold text-navy">{formatDate(data.updated_at)}</dd>
            </div>
          </dl>
          <div className="mt-6 flex flex-wrap gap-3">
            {data.status === 'open' && <button type="button" className="btn btn-secondary disabled:opacity-50" disabled={busy} onClick={() => changeStatus('close')}>Close RFQ</button>}
            {['draft', 'open', 'closed'].includes(data.status) && <button type="button" className="btn border border-red-200 bg-red-50 text-red-800 disabled:opacity-50" disabled={busy} onClick={() => changeStatus('cancel')}>Cancel RFQ</button>}
          </div>
          {['awarded', 'cancelled'].includes(data.status) && <p className="mt-4 text-sm text-muted">No further status changes are available.</p>}
        </>
      )}
      {mutation.isPending && <p role="status" className="mt-4 text-muted">Saving change…</p>}
      {mutation.isSuccess && <p role="status" className="mt-4 text-success">RFQ status updated successfully.</p>}
      {mutation.isError && <p role="alert" className="mt-4 rounded-lg bg-red-50 p-3 text-red-800">{mutation.error.message}</p>}
    </section>
  )
}
