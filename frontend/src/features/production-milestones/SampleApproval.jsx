import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import { request } from '../../services/api.js'

export default function SampleApproval({ order, user, options }) {
  const client = useQueryClient()
  const path = `/api/orders/${order.id}/samples`
  const key = ['production-sample', user.id, order.id, options.baseUrl]
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => request(path, { ...options, signal }),
    refetchInterval: 30_000,
  })
  const sample = query.data
  const mutation = useMutation({
    mutationFn: (body) => request(user.role === 'buyer' ? `${path}/${sample.id}` : path, {
      ...options, body, method: user.role === 'buyer' ? 'PATCH' : 'POST',
    }),
    onSuccess: (updated) => client.setQueryData(key, updated),
  })

  function submit(event) {
    event.preventDefault()
    const data = Object.fromEntries(new FormData(event.currentTarget))
    if (user.role === 'buyer') data.status = event.nativeEvent.submitter?.value || ''
    mutation.mutate(data)
  }

  return (
    <section className="space-y-3 rounded-xl border border-line p-4" aria-label="Sample approval">
      <h3 className="font-semibold text-navy">Sample approval</h3>
      <RequestError error={query.error || mutation.error} />
      {query.isPending && <p role="status">Loading sample…</p>}
      {query.isSuccess && !sample && <p className="text-sm text-muted">No sample has been submitted.</p>}
      {sample && (
        <dl className="space-y-1 text-sm">
          <div><dt className="inline font-semibold">Status</dt> <dd className="inline capitalize">{sample.status}</dd></div>
          <div><dt className="inline font-semibold">Measurements</dt> <dd className="whitespace-pre-wrap">{sample.measurements}</dd></div>
          {sample.notes && <div><dt className="inline font-semibold">Notes</dt> <dd className="whitespace-pre-wrap">{sample.notes}</dd></div>}
          {sample.review_comment && <div><dt className="inline font-semibold">Review comment</dt> <dd className="whitespace-pre-wrap">{sample.review_comment}</dd></div>}
        </dl>
      )}
      {order.status === 'in-production' && query.isSuccess && (
        user.role === 'buyer' && sample?.status === 'submitted' ? (
          <form onSubmit={submit} className="space-y-3">
            <label className="block text-sm font-medium">Review comment
              <textarea name="review_comment" maxLength={2000} rows={2} className="mt-1 block w-full rounded-lg border border-line px-3 py-2" />
            </label>
            <div className="flex flex-wrap gap-2">
              <button type="submit" className="btn btn-primary" value="approved" disabled={mutation.isPending}>Approve sample</button>
              <button type="submit" className="btn btn-secondary" value="rejected" disabled={mutation.isPending}>Reject sample</button>
            </div>
          </form>
        ) : user.role === 'manufacturer' && (!sample || sample.status === 'rejected') && (
          <form onSubmit={submit} className="space-y-3">
            <label className="block text-sm font-medium">Sample measurements
              <textarea name="measurements" required maxLength={2000} rows={2} className="mt-1 block w-full rounded-lg border border-line px-3 py-2" />
            </label>
            <label className="block text-sm font-medium">Sample notes
              <textarea name="notes" maxLength={2000} rows={2} className="mt-1 block w-full rounded-lg border border-line px-3 py-2" />
            </label>
            <button type="submit" className="btn btn-primary" disabled={mutation.isPending}>Submit sample for review</button>
          </form>
        )
      )}
    </section>
  )
}
