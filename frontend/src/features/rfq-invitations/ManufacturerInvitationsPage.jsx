import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  listManufacturerInvitations,
  respondToRFQInvitation,
} from '../../services/api.js'
import { getCurrentUser } from "../auth/api.js";
import ManufacturerClarificationsPanel from '../rfq-clarifications/ManufacturerClarificationsPanel.jsx'
import InvitationQuotation from './InvitationQuotation.jsx'
import InvitationDrawings from '../rfq-drawings/InvitationDrawings.jsx'

export default function ManufacturerInvitationsPage() {
  const queryClient = useQueryClient()
  const identityQuery = useQuery({
    queryKey: ['current-user'],
    queryFn: getCurrentUser,
    refetchOnMount: 'always',
  })
  const manufacturerId = identityQuery.data?.id
  const invitationsQuery = useQuery({
    queryKey: ['manufacturer-invitations', manufacturerId],
    queryFn: listManufacturerInvitations,
    enabled: identityQuery.data?.role === 'manufacturer' && Boolean(manufacturerId),
  })
  const responseMutation = useMutation({
    mutationFn: ({ invitationId, status }) => respondToRFQInvitation(invitationId, status),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['manufacturer-invitations', manufacturerId] }),
  })

  if (identityQuery.isPending) return <p role="status">Loading invitation access…</p>
  if (identityQuery.isError) return <p role="alert">{identityQuery.error.message}</p>
  if (identityQuery.data.role !== 'manufacturer') {
    return <p role="alert">An active manufacturer account is required to view these invitations.</p>
  }

  return (
    <section aria-labelledby="manufacturer-invitations-title" className="mx-auto w-full max-w-5xl">
      <p className="text-sm font-semibold text-brand-dark">Manufacturer workspace</p>
      <h1 id="manufacturer-invitations-title" className="mt-2 text-3xl font-semibold text-navy sm:text-4xl">RFQ invitations</h1>
      <p className="mt-3 max-w-2xl text-muted">Review invitations sent to your workshops. Accept or decline while the RFQ is open and its quotation deadline has not passed.</p>

      {invitationsQuery.isPending && <p className="mt-6 text-muted" role="status">Loading invitations…</p>}
      {invitationsQuery.isError && <p className="mt-6 rounded-lg bg-red-50 p-3 text-red-800" role="alert">{invitationsQuery.error.message}</p>}
      {responseMutation.isError && <p className="mt-6 rounded-lg bg-red-50 p-3 text-red-800" role="alert">{responseMutation.error.message}</p>}
      {invitationsQuery.data?.length === 0 && (
        <div className="mt-6 rounded-2xl border border-dashed border-line bg-white p-8 text-center">
          <h2 className="font-semibold text-navy">No invitations yet</h2>
          <p className="mt-2 text-sm text-muted">New buyer invitations for your workshops will appear here.</p>
        </div>
      )}
      <div className="mt-6 space-y-4">
        {invitationsQuery.data?.map((invitation) => {
          const canRespond = invitation.can_respond
          return (
            <article key={invitation.id} className="rounded-2xl border border-line bg-white p-5">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div>
                <p className="text-sm text-muted">{invitation.workshop_name} · RFQ #{invitation.rfq.id}</p>
                <h2 className="mt-1 text-lg font-semibold text-navy">{invitation.rfq.title}</h2>
                <p className="mt-1 text-sm text-muted">{invitation.rfq.process} · {invitation.rfq.material}</p>
              </div>
              <span className={`rounded-full px-3 py-1 text-sm font-semibold capitalize ${invitation.status === 'accepted' ? 'bg-emerald-50 text-emerald-800' : invitation.status === 'declined' ? 'bg-red-50 text-red-800' : 'bg-amber-50 text-amber-900'}`}>
                {invitation.status}
              </span>
            </div>
            <dl className="mt-5 grid gap-3 border-t border-line pt-4 text-sm sm:grid-cols-2 lg:grid-cols-4">
              <div><dt className="text-muted">Quantity</dt><dd className="mt-1 font-medium text-ink">{invitation.rfq.quantity}</dd></div>
              <div><dt className="text-muted">Dimensions</dt><dd className="mt-1 font-medium text-ink">{invitation.rfq.dimensions || 'Not specified'}</dd></div>
              <div><dt className="text-muted">Tolerances</dt><dd className="mt-1 font-medium text-ink">{invitation.rfq.tolerances || 'Not specified'}</dd></div>
              <div><dt className="text-muted">Special instructions</dt><dd className="mt-1 font-medium text-ink">{invitation.rfq.special_instructions || 'None'}</dd></div>
              <div><dt className="text-muted">Delivery location</dt><dd className="mt-1 font-medium text-ink">{invitation.rfq.delivery_location || 'Not specified'}</dd></div>
              <div><dt className="text-muted">Quotation deadline</dt><dd className="mt-1 font-medium text-ink">{new Date(invitation.rfq.deadline).toLocaleString()}</dd></div>
            </dl>
            {(invitation.status === 'pending' || invitation.status === 'accepted') && (
              <InvitationDrawings rfqId={invitation.rfq.id} userId={manufacturerId} />
            )}
            {invitation.status === 'pending' && canRespond && (
              <div className="mt-4 flex flex-wrap gap-3">
                <button
                  className="btn btn-primary"
                  type="button"
                  disabled={responseMutation.isPending}
                  onClick={() => responseMutation.mutate({ invitationId: invitation.id, status: 'accepted' })}
                >
                  Accept invitation
                </button>
                <button
                  className="btn btn-secondary"
                  type="button"
                  disabled={responseMutation.isPending}
                  onClick={() => responseMutation.mutate({ invitationId: invitation.id, status: 'declined' })}
                >
                  Decline invitation
                </button>
              </div>
            )}
            {invitation.status === 'pending' && !canRespond && (
              <p className="mt-4 text-sm text-muted">The RFQ response window is closed.</p>
            )}
            {invitation.status === 'accepted' && <InvitationQuotation invitation={invitation} manufacturerId={manufacturerId} />}
            <ManufacturerClarificationsPanel invitationId={invitation.id} manufacturerId={manufacturerId} />
            </article>
          )
        })}
      </div>
    </section>
  )
}
