import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import RFQStatusPanel from './RFQStatusPanel.jsx'
import RFQInvitationPanel from '../rfq-invitations/RFQInvitationPanel.jsx'
import BuyerClarificationsPanel from '../rfq-clarifications/BuyerClarificationsPanel.jsx'
import SupplierAwardPanel from '../supplier-award/SupplierAwardPanel.jsx'
import { buyerRFQKey, buyerRFQsKey, getBuyerRFQ, publishBuyerRFQ } from './rfqQueries.js'

function BuyerRFQDetail({ id, user, token }) {
  const client = useQueryClient()
  const rfq = useQuery({ queryKey: buyerRFQKey(user.id, id), queryFn: ({ signal }) => getBuyerRFQ(id, signal) })
  const publish = useMutation({
    mutationFn: () => publishBuyerRFQ(id),
    onSuccess: async (saved) => {
      client.setQueryData(buyerRFQKey(user.id, id), saved)
      await Promise.all([
        client.invalidateQueries({ queryKey: buyerRFQsKey(user.id) }),
        client.invalidateQueries({ queryKey: ['rfq-status', user.id, String(id)] }),
        client.invalidateQueries({ queryKey: ['rfq-matches', user.id, id] }),
      ])
    },
  })
  const record = rfq.data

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
          {record.status === 'draft' && (
            <button type="button" className="btn btn-primary disabled:opacity-50" disabled={publish.isPending} onClick={() => publish.mutate()}>
              {publish.isPending ? 'Publishing…' : 'Publish RFQ'}
            </button>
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
      <SupplierAwardPanel key={`${user.id}:${id}`} rfqId={id} user={user} accessToken={token} />
    </WorkspaceContent>
  )
}
