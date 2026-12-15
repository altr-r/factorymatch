import { useState } from 'react'
import { CheckCircle2, CircleAlert } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useParams } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { displayDateTime, localDateTime } from '../../services/dates.js'
import { rfqPublishChecks } from './rfqPublishChecks.js'
import { buyerRFQKey, buyerRFQsKey, getBuyerRFQ, listBuyerRFQs, saveBuyerRFQ } from './rfqQueries.js'

const formFields = [
  { name: 'title', label: 'RFQ title', requiredForPublish: true },
  { name: 'process', label: 'Manufacturing process', requiredForPublish: true, hint: 'Use the same process wording as workshop capabilities.' },
  { name: 'material', label: 'Material', requiredForPublish: true, hint: 'Use the same material wording as workshop capabilities.' },
  { name: 'quantity', label: 'Quantity', type: 'number', requiredForPublish: true },
  { name: 'dimensions', label: 'Dimensions', requiredForPublish: true, hint: 'Example: 100 x 50 x 10 mm.' },
  { name: 'tolerances', label: 'Tolerances', hint: 'Required unless special instructions are provided.' },
  { name: 'delivery_location', label: 'Delivery location', requiredForPublish: true },
  { name: 'deadline', label: 'Quotation deadline', type: 'datetime-local', requiredForPublish: true, hint: 'Must be in the future when publishing.' },
]

export function RFQListPage({ comparison = false }) {
  const { user } = useAuth()
  const list = useQuery({ queryKey: buyerRFQsKey(user.id), queryFn: ({ signal }) => listBuyerRFQs(signal) })
  const rows = comparison ? list.data?.filter((rfq) => rfq.status !== 'draft') : list.data

  return (
    <WorkspaceContent title={comparison ? 'Compare quotations' : 'My RFQs'}
      description={comparison ? 'Choose an RFQ to review its latest supplier offers.' : 'Create requests and manage their quotation windows.'}
      actions={<Link className="btn btn-primary" to="/rfqs/new">Create RFQ</Link>}>
      <RequestError error={list.error} />
      {list.isPending && <p role="status">Loading RFQs…</p>}
      {rows?.length === 0 && <p className="rounded-xl border border-dashed border-line bg-white p-5">{comparison ? 'No published RFQs to compare yet.' : 'You have no RFQs yet.'}</p>}
      {rows?.length > 0 && (
        <ul className="divide-y divide-line rounded-2xl border border-line bg-white">
          {rows.map((rfq) => (
            <li key={rfq.id} className="flex flex-wrap items-center justify-between gap-3 p-5">
              <div className="min-w-0">
                <Link className="font-semibold text-navy hover:underline" to={`/rfqs/${rfq.id}${comparison ? '/quotations/compare' : ''}`}>{rfq.title || `Untitled RFQ #${rfq.id}`}</Link>
                <p className="mt-1 text-sm text-muted">{[rfq.process, rfq.material, displayDateTime(rfq.deadline)].filter(Boolean).join(' · ')}</p>
              </div>
              <span className="rounded-full bg-cloud px-3 py-1 text-sm font-medium capitalize">{rfq.status}</span>
            </li>
          ))}
        </ul>
      )}
    </WorkspaceContent>
  )
}

function RFQDraftForm({ rfq, buyerId }) {
  const [values, setValues] = useState(() => ({ ...rfq, deadline: localDateTime(rfq?.deadline) }))
  const navigate = useNavigate()
  const client = useQueryClient()
  const mutation = useMutation({
    mutationFn: (body) => saveBuyerRFQ(rfq?.id, body),
    onSuccess: (saved) => {
      client.setQueryData(buyerRFQKey(buyerId, saved.id), saved)
      void client.invalidateQueries({ queryKey: buyerRFQsKey(buyerId) })
      navigate(`/rfqs/${saved.id}`)
    },
  })

  function submit(event) {
    event.preventDefault()
    const fields = Object.fromEntries(new FormData(event.currentTarget))
    const deadline = fields.deadline ? new Date(fields.deadline).toISOString() : '0001-01-01T00:00:00Z'
    mutation.mutate({ ...fields, deadline, quantity: Number(fields.quantity) })
  }

  const checks = rfqPublishChecks(values)
  const readyCount = checks.filter(([, ready]) => ready).length
  return (
    <form className="space-y-5 rounded-2xl border border-line bg-white p-5 sm:p-7" onSubmit={submit}>
      <section aria-label="Publish readiness" className="rounded-xl bg-cloud p-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="font-semibold text-navy">Publish readiness</h2>
          <span className="text-sm font-medium text-muted">{readyCount} of {checks.length} complete</span>
        </div>
        <p className="mt-1 text-sm text-muted">Drafts can be saved incomplete. Every item below is required before publishing.</p>
        <ul className="mt-3 grid gap-2 sm:grid-cols-2">
          {checks.map(([label, ready]) => (
            <li key={label} className={`flex items-center gap-2 text-sm ${ready ? 'text-success' : 'text-muted'}`}>
              {ready ? <CheckCircle2 size={16} /> : <CircleAlert size={16} />} {label}
            </li>
          ))}
        </ul>
      </section>
      <fieldset disabled={mutation.isPending} className="grid gap-4 sm:grid-cols-2">
        {formFields.map(({ name, label, type = 'text', requiredForPublish, hint }) => (
          <label className="text-sm font-medium" key={name}>{label}{requiredForPublish && <span className="text-red-700"> *</span>}
            <input className="mt-1 block w-full rounded-lg border border-line px-3 py-2.5" name={name} type={type}
              value={values?.[name] || ''} onChange={(event) => setValues((current) => ({ ...current, [name]: event.target.value }))}
              aria-describedby={hint ? `${name}-hint` : undefined}
              min={type === 'number' ? '1' : undefined} step={type === 'number' ? '1' : undefined} />
            {hint && <span id={`${name}-hint`} className="mt-1 block text-xs font-normal text-muted">{hint}</span>}
          </label>
        ))}
        <label className="text-sm font-medium sm:col-span-2">Special instructions
          <textarea className="mt-1 block w-full rounded-lg border border-line px-3 py-2.5" name="special_instructions" rows={4}
            value={values?.special_instructions || ''} onChange={(event) => setValues((current) => ({ ...current, special_instructions: event.target.value }))} />
          <span className="mt-1 block text-xs font-normal text-muted">Required unless tolerances are provided.</span>
        </label>
      </fieldset>
      <RequestError error={mutation.error} />
      <button type="submit" className="btn btn-primary disabled:opacity-50" disabled={mutation.isPending}>{mutation.isPending ? 'Saving…' : 'Save draft'}</button>
    </form>
  )
}

export function RFQEditorPage() {
  const { id } = useParams()
  const { user } = useAuth()
  const rfq = useQuery({
    queryKey: buyerRFQKey(user.id, id),
    queryFn: ({ signal }) => getBuyerRFQ(id, signal),
    enabled: Boolean(id),
  })
  return (
    <WorkspaceContent title={id ? 'Edit RFQ draft' : 'Create RFQ'} description="Save the request as a draft. Set a future quotation deadline before publishing."
      actions={<Link className="btn btn-secondary" to={id ? `/rfqs/${id}` : '/rfqs'}>Cancel</Link>}>
      {id && rfq.isPending && <p role="status">Loading draft…</p>}
      <RequestError error={rfq.error} />
      {rfq.data && rfq.data.status !== 'draft' && <p>This RFQ is {rfq.data.status}. Only drafts can be edited.</p>}
      {(!id || rfq.data?.status === 'draft') && <RFQDraftForm key={id || 'new'} rfq={rfq.data} buyerId={user.id} />}
    </WorkspaceContent>
  )
}
