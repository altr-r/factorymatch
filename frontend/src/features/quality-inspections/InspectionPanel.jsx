import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import { useToast } from '../../components/toast-context.js'
import { displayDateTime } from '../../services/dates.js'
import {
  closeQualityIssue,
  createInspection,
  flagQualityIssue,
  getInspectionPhotoViewUrl,
  listInspections,
  resolveQualityIssue,
} from './api.js'

const statuses = {
  open: 'Open',
  'under-review': 'Under review',
  resolved: 'Resolved',
  closed: 'Closed',
}

function PhotoButton({ orderId, inspectionId, photo, options }) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState(null)

  async function openPhoto() {
    setPending(true)
    setError(null)
    const tab = window.open('', '_blank')
    try {
      const result = await getInspectionPhotoViewUrl(orderId, inspectionId, photo.id, options)
      if (tab) tab.location.href = result.view_url
      else window.location.href = result.view_url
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
      <button type="button" className="btn btn-secondary mt-3 disabled:opacity-50" disabled={pending} onClick={openPhoto}>
        {pending ? 'Opening…' : 'View photo'}
      </button>
      <RequestError error={error} />
    </li>
  )
}

function IssueCard({ issue, user, pending, onAction }) {
  const [comment, setComment] = useState('')
  const [resolution, setResolution] = useState('')
  const [error, setError] = useState('')

  function submit(event, action) {
    event.preventDefault()
    if (action === 'flag' && !comment.trim()) {
      setError('Add a comment explaining why this issue needs review.')
      return
    }
    if (action === 'resolve' && !resolution.trim()) {
      setError('Document the resolution before resolving this issue.')
      return
    }
    setError('')
    const body = action === 'flag'
      ? { comment: comment.trim() }
      : action === 'resolve'
        ? { resolution: resolution.trim() }
        : { comment: comment.trim() }
    onAction({ issue, action, body })
  }

  return (
    <article className="rounded-lg border border-line bg-white p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h5 className="font-semibold text-navy">Issue #{issue.id}</h5>
        <span className="rounded-full bg-cloud px-3 py-1 text-xs font-semibold text-navy">{statuses[issue.status] || issue.status}</span>
      </div>
      <p className="mt-2 whitespace-pre-wrap text-sm text-muted">{issue.description}</p>
      {issue.resolution && (
        <p className="mt-3 rounded-lg bg-emerald-50 p-3 text-sm text-navy">
          <span className="font-semibold">Documented resolution: </span>{issue.resolution}
        </p>
      )}
      {issue.events?.length > 0 && (
        <ol className="mt-3 space-y-2 border-l-2 border-line pl-3">
          {issue.events.map((event) => (
            <li key={event.id} className="text-xs text-muted">
              <span className="font-semibold capitalize text-navy">{event.action.replaceAll('-', ' ')}</span>
              {' · '}{displayDateTime(event.created_at)} · User #{event.actor_id}
              {event.comment && <p className="mt-1 whitespace-pre-wrap">{event.comment}</p>}
            </li>
          ))}
        </ol>
      )}
      {user.role === 'buyer' && issue.status === 'open' && (
        <form className="mt-3 space-y-2" onSubmit={(event) => submit(event, 'flag')}>
          <label className="block text-sm font-medium text-navy">
            Review comment
            <textarea className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={2} maxLength={2000} value={comment} onChange={(event) => setComment(event.target.value)} />
          </label>
          <button className="btn btn-primary disabled:opacity-50" type="submit" disabled={pending}>Flag for review</button>
        </form>
      )}
      {user.role === 'manufacturer' && issue.status === 'under-review' && (
        <form className="mt-3 space-y-2" onSubmit={(event) => submit(event, 'resolve')}>
          <label className="block text-sm font-medium text-navy">
            Document resolution
            <textarea className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={2} maxLength={2000} value={resolution} onChange={(event) => setResolution(event.target.value)} />
          </label>
          <button className="btn btn-primary disabled:opacity-50" type="submit" disabled={pending}>Mark resolved</button>
        </form>
      )}
      {user.role === 'buyer' && issue.status === 'resolved' && (
        <form className="mt-3 space-y-2" onSubmit={(event) => submit(event, 'close')}>
          <label className="block text-sm font-medium text-navy">
            Closure comment (optional)
            <textarea className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={2} maxLength={2000} value={comment} onChange={(event) => setComment(event.target.value)} />
          </label>
          <button className="btn btn-secondary disabled:opacity-50" type="submit" disabled={pending}>Close issue</button>
        </form>
      )}
      {error && <p role="alert" className="mt-2 text-sm text-red-700">{error}</p>}
    </article>
  )
}

function InspectionCard({ inspection, user, options, pending, onAction }) {
  return (
    <article className="space-y-3 rounded-xl border border-line p-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h4 className="font-semibold text-navy">Inspection #{inspection.id}</h4>
          <p className="mt-1 text-xs text-muted">
            Recorded {displayDateTime(inspection.created_at)}
            {inspection.created_by_id ? ` · User #${inspection.created_by_id}` : ''}
          </p>
        </div>
      </div>
      <dl className="grid gap-3 text-sm sm:grid-cols-2">
        <div><dt className="font-semibold text-navy">Checklist</dt><dd className="mt-1 whitespace-pre-wrap text-muted">{inspection.checklist}</dd></div>
        <div><dt className="font-semibold text-navy">Measured results</dt><dd className="mt-1 whitespace-pre-wrap text-muted">{inspection.results}</dd></div>
      </dl>
      {inspection.photos?.length > 0 && (
        <ul className="grid gap-3 sm:grid-cols-2">
          {inspection.photos.map((photo) => (
            <PhotoButton key={photo.id} orderId={inspection.order_id} inspectionId={inspection.id} photo={photo} options={options} />
          ))}
        </ul>
      )}
      {inspection.issues?.length > 0 ? (
        <section className="space-y-3" aria-label={`Quality issues for inspection ${inspection.id}`}>
          <h5 className="font-semibold text-navy">Quality issues</h5>
          {inspection.issues.map((issue) => (
            <IssueCard key={issue.id} issue={issue} user={user} pending={pending} onAction={onAction} />
          ))}
        </section>
      ) : <p className="text-sm text-muted">No quality issue was recorded.</p>}
    </article>
  )
}

export default function InspectionPanel({ order, user, options, scope }) {
  const client = useQueryClient()
  const notify = useToast()
  const key = ['quality-inspections', scope, order.id]
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => listInspections(order.id, { ...options, signal }),
    retry: false,
    refetchInterval: 30_000,
  })
  const createMutation = useMutation({
    mutationFn: (formData) => createInspection(order.id, formData, options),
    onSuccess: async () => {
      notify('Inspection record saved.')
      await client.invalidateQueries({ queryKey: key })
    },
  })
  const issueMutation = useMutation({
    mutationFn: ({ issue, action, body }) => {
      const actions = {
        flag: flagQualityIssue,
        resolve: resolveQualityIssue,
        close: closeQualityIssue,
      }
      return actions[action](order.id, issue.inspection_id, issue.id, body, options)
    },
    onSuccess: async (_data, variables) => {
      notify(variables.action === 'flag' ? 'Issue flagged for review.' : `Issue ${variables.action === 'resolve' ? 'resolved' : 'closed'}.`)
      await client.invalidateQueries({ queryKey: key })
    },
  })
  const inspections = Array.isArray(query.data) ? query.data : []

  function submitInspection(event) {
    event.preventDefault()
    createMutation.reset()
    const form = event.currentTarget
    createMutation.mutate(new FormData(form), {
      onSuccess: () => form.reset(),
    })
  }

  return (
    <section className="space-y-4 rounded-xl border border-line bg-cloud/40 p-4" aria-label="Quality inspections">
      <div>
        <h3 className="font-semibold text-navy">Quality inspection records</h3>
        <p className="mt-1 text-sm text-muted">Participant-submitted inspection information; it is not a certification or independent quality determination.</p>
      </div>
      <RequestError error={query.error || createMutation.error || issueMutation.error} />
      {query.isPending && <p role="status" className="text-sm text-muted">Loading inspection records…</p>}
      {query.isSuccess && inspections.length === 0 && <p className="text-sm text-muted">No inspection records have been added to this order.</p>}
      {inspections.map((inspection) => (
        <InspectionCard
          key={inspection.id}
          inspection={inspection}
          user={user}
          options={options}
          pending={issueMutation.isPending}
          onAction={(action) => issueMutation.mutate(action)}
        />
      ))}
      <form className="space-y-3 rounded-lg border border-line bg-white p-4" onSubmit={submitInspection}>
        <h4 className="font-semibold text-navy">Add inspection record</h4>
        <label className="block text-sm font-medium text-navy">
          Inspection checklist
          <textarea name="checklist" className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={3} maxLength={10000} required />
        </label>
        <label className="block text-sm font-medium text-navy">
          Measured results
          <textarea name="results" className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={3} maxLength={10000} required />
        </label>
        <label className="block text-sm font-medium text-navy">
          Quality issue notes (optional)
          <textarea name="issue_notes" className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={2} maxLength={2000} />
        </label>
        <label className="block text-sm font-medium text-navy">
          Inspection photographs (optional)
          <input name="photos" type="file" multiple accept="image/jpeg,image/png,image/webp" className="mt-1 block w-full rounded-lg border border-line px-3 py-2 text-sm" />
          <span className="mt-1 block text-xs font-normal text-muted">Up to 5 JPEG, PNG, or WebP images, 10 MB each.</span>
        </label>
        <button className="btn btn-primary disabled:opacity-50" type="submit" disabled={createMutation.isPending}>
          {createMutation.isPending ? 'Saving inspection…' : 'Save inspection record'}
        </button>
      </form>
    </section>
  )
}
