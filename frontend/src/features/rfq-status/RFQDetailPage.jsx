import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import RFQStatusPanel from './RFQStatusPanel.jsx'
import RFQInvitationPanel from '../rfq-invitations/RFQInvitationPanel.jsx'
import BuyerClarificationsPanel from '../rfq-clarifications/BuyerClarificationsPanel.jsx'
import SupplierAwardPanel from '../supplier-award/SupplierAwardPanel.jsx'
import DrawingsPanel from '../rfq-drawings/DrawingsPanel.jsx'
import { buyerRFQKey, buyerRFQsKey, getBuyerRFQ, publishBuyerRFQ } from './rfqQueries.js'
import { rfqPublishChecks } from './rfqPublishChecks.js'
import { displayDateTime } from '../../services/dates.js'
import { useToast } from '../../components/toast-context.js'

function BuyerRFQDetail({ id, user, token }) {
  const client = useQueryClient()
  const notify = useToast()
  const rfq = useQuery({ queryKey: buyerRFQKey(user.id, id), queryFn: ({ signal }) => getBuyerRFQ(id, signal) })
  const publish = useMutation({
    mutationFn: () => publishBuyerRFQ(id),
    onSuccess: async (saved) => {
      notify('RFQ published.')
      client.setQueryData(buyerRFQKey(user.id, id), saved)
      await Promise.all([
        client.invalidateQueries({ queryKey: buyerRFQsKey(user.id) }),
        client.invalidateQueries({ queryKey: ['rfq-status', user.id, String(id)] }),
        client.invalidateQueries({ queryKey: ['rfq-matches', user.id, id] }),
      ])
    },
  })
  const record = rfq.data
  const checks = record ? rfqPublishChecks(record) : []
  const missing = checks.filter(([, ready]) => !ready).map(([label]) => label)

  return (
    <WorkspaceContent title={record?.title || `RFQ #${id}`}
      description={record && [record.process, record.material, record.quantity ? `Quantity ${record.quantity}` : ''].filter(Boolean).join(' · ')}
      actions={
        <>
          <Link className="btn btn-secondary" to="/rfqs">My RFQs</Link>
          {record?.status === 'draft' && <Link className="btn btn-secondary" to={`/rfqs/${id}/edit`}>Edit draft</Link>}
          {record && record.status !== 'draft' && <Link className="btn btn-primary" to={`/rfqs/${id}/quotations/compare`}>Compare quotations</Link>}
        </>
      }>
      <RequestError error={rfq.error || publish.error} />
      {rfq.isPending && <p role="status">Loading RFQ…</p>}
      {record && (
        <>
          <section aria-label="RFQ specification" className="rounded-2xl border border-line bg-white p-6">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div><h2 className="text-xl font-semibold text-navy">Specification</h2><p className="mt-1 text-sm text-muted">Requirements suppliers use to prepare quotations.</p></div>
              <span className="rounded-full bg-cloud px-3 py-1 text-sm font-semibold capitalize text-navy">{record.status}</span>
            </div>
            <dl className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {[
                ['Process', record.process], ['Material', record.material], ['Quantity', record.quantity],
                ['Dimensions', record.dimensions], ['Tolerances', record.tolerances], ['Delivery location', record.delivery_location],
                ['Quotation deadline', displayDateTime(record.deadline)], ['Created', displayDateTime(record.created_at)], ['Last updated', displayDateTime(record.updated_at)],
              ].map(([label, value]) => (
                <div key={label} className="rounded-xl bg-cloud p-4"><dt className="text-sm font-medium text-muted">{label}</dt><dd className="mt-1 break-words font-semibold text-navy">{value || 'Not specified'}</dd></div>
              ))}
            </dl>
            <div className="mt-4 rounded-xl bg-cloud p-4">
              <h3 className="text-sm font-medium text-muted">Special instructions</h3>
              <p className="mt-1 whitespace-pre-wrap leading-7 text-ink">{record.special_instructions || 'Not specified'}</p>
            </div>
          </section>
          <DrawingsPanel
            rfqId={id}
            userId={user.id}
            canUpload={record.status === 'draft' || record.status === 'open'}
            locked={record.status !== 'draft' && record.status !== 'open'}
          />
          {record.status === 'draft' && (
            <section aria-label="Publish RFQ" className="rounded-2xl border border-line bg-white p-6">
              <h2 className="text-xl font-semibold text-navy">Publish RFQ</h2>
              {missing.length ? <p className="mt-2 text-sm leading-6 text-muted">Complete before publishing: {missing.join(', ')}.</p>
                : <p className="mt-2 text-sm text-success">All publish requirements are complete.</p>}
              <div className="mt-4 flex flex-wrap gap-3">
                <button type="button" className="btn btn-primary disabled:opacity-50" disabled={publish.isPending || missing.length > 0} onClick={() => publish.mutate()}>
                  {publish.isPending ? 'Publishing…' : 'Publish RFQ'}
                </button>
                <Link className="btn btn-secondary" to={`/rfqs/${id}/edit`}>Edit draft</Link>
              </div>
            </section>
          )}
          <RFQStatusPanel rfqId={id} buyerId={user.id} accessToken={token} />
          {record.status !== 'draft' && record.process?.trim() && record.material?.trim() && (
            <>
              <RFQInvitationPanel rfqId={id} buyerId={user.id} />
              <BuyerClarificationsPanel rfqId={id} />
            </>
          )}
        </>
      )}
    </WorkspaceContent>
  )
}

export default function RFQDetailPage() {
  const { id } = useParams()
  const { user, token } = useAuth()
  if (user.role === 'buyer') return <BuyerRFQDetail key={`${user.id}:${id}`} id={id} user={user} token={token} />
  return (
    <WorkspaceContent title={`RFQ #${id}`} actions={<Link className="btn btn-secondary" to="/manufacturer/invitations">RFQ invitations</Link>}>
      <DrawingsPanel rfqId={id} userId={user.id} canUpload={false} />
      <SupplierAwardPanel key={`${user.id}:${id}`} rfqId={id} user={user} accessToken={token} />
    </WorkspaceContent>
  )
}
