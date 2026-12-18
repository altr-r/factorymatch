import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import { useToast } from '../../components/toast-context.js'
import { request, requestForm } from '../../services/api.js'
import { displayDateTime } from '../../services/dates.js'

function PhotoButton({ orderId, sampleId, photo }) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState(null)
  async function openPhoto() {
    setPending(true)
    setError(null)
    const tab = window.open('', '_blank')
    try {
      const result = await request(`/api/orders/${orderId}/samples/${sampleId}/photos/${photo.id}/download-url`)
      if (tab) tab.location.href = result.download_url
      else window.location.href = result.download_url
    } catch (caught) {
      tab?.close()
      setError(caught)
    } finally {
      setPending(false)
    }
  }
  return (
    <li className="rounded-lg border border-line bg-white p-3">
      <p className="break-words text-sm font-medium text-navy">{photo.original_filename}</p>
      <p className="mt-1 text-xs text-muted">{photo.format?.toUpperCase()} · {Math.max(1, Math.round(photo.size_bytes / 1024))} KB</p>
      <button type="button" onClick={openPhoto} disabled={pending}
        className="btn btn-secondary mt-3 transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none">
        {pending ? 'Opening…' : 'View photo'}
      </button>
      <RequestError error={error} />
    </li>
  )
}

function SampleCard({ orderId, sample, latest }) {
  return (
    <article className="rounded-xl border border-line bg-cloud/60 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h4 className="font-semibold text-navy">Sample #{sample.id}{latest ? ' · Latest' : ''}</h4>
        <span className="rounded-full bg-white px-2.5 py-1 text-xs font-semibold capitalize text-navy">{sample.status}</span>
      </div>
      <p className="mt-1 text-xs text-muted">Submitted {displayDateTime(sample.created_at)}</p>
      <dl className="mt-3 space-y-2 text-sm">
        <div><dt className="font-semibold text-navy">Measurements</dt><dd className="whitespace-pre-wrap text-muted">{sample.measurements}</dd></div>
        {sample.notes && <div><dt className="font-semibold text-navy">Notes</dt><dd className="whitespace-pre-wrap text-muted">{sample.notes}</dd></div>}
        {sample.review_comment && <div><dt className="font-semibold text-navy">Review comment</dt><dd className="whitespace-pre-wrap text-muted">{sample.review_comment}</dd></div>}
      </dl>
      {sample.photos?.length > 0 ? (
        <ul className="mt-4 grid gap-3 sm:grid-cols-2">
          {sample.photos.map((photo) => <PhotoButton key={photo.id} orderId={orderId} sampleId={sample.id} photo={photo} />)}
        </ul>
      ) : <p className="mt-3 text-sm text-muted">No photos were attached to this sample.</p>}
    </article>
  )
}

export default function SampleApproval({ order, user, options }) {
  const client = useQueryClient()
  const notify = useToast()
  const [reviewError, setReviewError] = useState('')
  const path = `/api/orders/${order.id}/samples`
  const key = ['production-sample-history', user.id, order.id, options.baseUrl]
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => request(`${path}/history`, { ...options, signal }),
    refetchInterval: 30_000,
  })
  const samples = Array.isArray(query.data) ? query.data : []
  const sample = samples[0]
  const mutation = useMutation({
    mutationFn: ({ formData, body }) => user.role === 'buyer'
      ? request(`${path}/${sample.id}`, { ...options, body, method: 'PATCH' })
      : requestForm(path, formData),
    onSuccess: (_updated, variables) => {
      notify(user.role === 'buyer'
        ? `Sample ${variables.body.status}.`
        : 'Sample submitted for buyer review.')
      return client.invalidateQueries({ queryKey: key })
    },
  })

  function submit(event) {
    event.preventDefault()
    const form = event.currentTarget
    if (user.role === 'buyer') {
      const data = Object.fromEntries(new FormData(form))
      data.status = event.nativeEvent.submitter?.value || ''
      if (data.status === 'rejected' && !String(data.review_comment || '').trim()) {
        setReviewError('Explain why the sample is being rejected.')
        form.elements.review_comment?.focus()
        return
      }
      setReviewError('')
      mutation.mutate({ body: data })
      return
    }
    mutation.mutate({ formData: new FormData(form) }, { onSuccess: () => form.reset() })
  }

  return (
    <section className="space-y-4 rounded-xl border border-line p-4" aria-label="Sample approval">
      <div>
        <h3 className="font-semibold text-navy">Sample approval</h3>
        <p className="mt-1 text-sm text-muted">Review sample photos and measurements before production stages that require approval.</p>
      </div>
      <RequestError error={query.error || mutation.error} />
      {query.isPending && <p role="status">Loading sample history…</p>}
      {query.isSuccess && samples[0]?.status === 'approved' && <p className="rounded-lg bg-green-50 p-3 text-sm text-success">Sample approved. {order.sample_required ? 'Production milestones' : 'Milestones gated by sample approval'} can now progress.</p>}
      {query.isSuccess && order.sample_required && samples[0]?.status !== 'approved' && <p className="rounded-lg bg-amber-50 p-3 text-sm text-warning">The buyer requires an approved sample on this order. Milestones can be planned, but none can progress until the latest sample is approved.</p>}
      {query.isSuccess && samples.length === 0 && <p className="text-sm text-muted">{order.sample_required ? 'The buyer required a sample on this order. No sample has been submitted yet.' : 'No sample has been submitted.'}</p>}
      {samples.map((row, index) => <SampleCard key={row.id} orderId={order.id} sample={row} latest={index === 0} />)}
      {order.status === 'in-production' && query.isSuccess && (
        user.role === 'buyer' && sample?.status === 'submitted' ? (
          <form onSubmit={submit} className="space-y-3">
            <label className="block text-sm font-medium">Review comment
              <textarea name="review_comment" maxLength={2000} rows={2} className="mt-1 block w-full rounded-lg border border-line px-3 py-2" />
              <span className="mt-1 block text-xs font-normal text-muted">Required when rejecting, optional when approving.</span>
            </label>
            {reviewError && <p role="alert" className="text-sm text-red-700">{reviewError}</p>}
            <div className="flex flex-wrap gap-2">
              <button type="submit" value="approved" disabled={mutation.isPending}
                className="btn btn-primary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none">
                {mutation.isPending ? 'Saving…' : 'Approve sample'}
              </button>
              <button type="submit" value="rejected" disabled={mutation.isPending}
                className="btn btn-secondary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none">
                Reject sample
              </button>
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
            <label className="block text-sm font-medium">Sample photos
              <input name="photos" type="file" required multiple accept="image/jpeg,image/png,image/webp"
                className="mt-1 block w-full rounded-lg border border-line px-3 py-2 text-sm" />
              <span className="mt-1 block text-xs font-normal text-muted">Attach 1–5 JPEG, PNG, or WebP photos, up to 10 MB each.</span>
            </label>
            <button type="submit" disabled={mutation.isPending}
              className="btn btn-primary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none">
              {mutation.isPending ? 'Uploading sample…' : 'Submit sample for review'}
            </button>
          </form>
        )
      )}
    </section>
  )
}
