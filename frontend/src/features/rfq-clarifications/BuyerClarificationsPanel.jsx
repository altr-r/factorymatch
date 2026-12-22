import { useQuery } from '@tanstack/react-query'
import { getBuyerRFQClarifications } from '../../services/api.js'
import { getCurrentUser } from '../auth/api.js'
import ClarificationConversation from './ClarificationConversation.jsx'

export default function BuyerClarificationsPanel({ rfqId }) {
  const identityQuery = useQuery({
    queryKey: ['current-user'],
    queryFn: getCurrentUser,
    refetchOnMount: 'always',
  })
  const isBuyer = identityQuery.data?.role === 'buyer'
  const userId = identityQuery.data?.id
  const threadsQuery = useQuery({
    queryKey: ['buyer-rfq-clarifications', userId, rfqId],
    queryFn: () => getBuyerRFQClarifications(rfqId),
    enabled: isBuyer && Boolean(userId) && Boolean(rfqId),
  })

  if (identityQuery.isPending) {
    return <p className="mt-6 text-muted" role="status">Loading clarification access…</p>
  }
  if (identityQuery.isError) {
    return <p className="mt-6 rounded-xl border border-line bg-white p-4 text-muted" role="alert">{identityQuery.error.message}</p>
  }
  if (!isBuyer) return null

  return (
    <section aria-labelledby="buyer-clarifications-title" className="mt-8 rounded-2xl border border-line bg-white p-6 sm:p-8">
      <p className="text-sm font-semibold text-brand-dark">Clarifications · RFQ #{rfqId}</p>
      <h2 id="buyer-clarifications-title" className="mt-2 text-2xl font-semibold text-navy">Manufacturer questions</h2>
      <p className="mt-2 text-sm text-muted">Each invited workshop has a separate conversation. Replies are visible only to you and that workshop.</p>
      {threadsQuery.isPending && <p className="mt-5 text-muted" role="status">Loading conversations…</p>}
      {threadsQuery.isError && <p className="mt-5 rounded-lg bg-red-50 p-3 text-red-800" role="alert">{threadsQuery.error.message}</p>}
      {threadsQuery.data?.length === 0 && (
        <p className="mt-5 rounded-xl border border-dashed border-line p-5 text-sm text-muted">
          No invitations are associated with this RFQ yet.
        </p>
      )}
      <div className="mt-5 space-y-4">
        {threadsQuery.data?.map((thread) => (
          <article key={thread.invitation_id} className="rounded-xl border border-line p-4 sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h3 className="font-semibold text-navy">{thread.workshop_name}</h3>
                <p className="mt-1 text-sm text-muted">Invitation {thread.invitation_status}</p>
              </div>
              <span className="rounded-full bg-cloud px-3 py-1 text-xs font-semibold text-ink">
                {thread.total_messages ?? thread.messages.length} message{(thread.total_messages ?? thread.messages.length) === 1 ? '' : 's'}
              </span>
            </div>
            <ClarificationConversation role="buyer" rfqId={rfqId} userId={userId} thread={thread} />
          </article>
        ))}
      </div>
    </section>
  )
}
