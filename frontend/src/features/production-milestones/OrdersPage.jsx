import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { request } from '../../services/api.js'
import { listOrders } from './api.js'

export default function OrdersPage() {
  const { user, token } = useAuth()
  const client = useQueryClient()
  const orders = useQuery({
    queryKey: ['production-orders', user.id],
    queryFn: ({ signal }) => listOrders({ accessToken: token, signal }),
    refetchInterval: 30_000,
  })
  const confirmation = useMutation({
    mutationFn: (id) => request(`/api/orders/${id}/confirm`, { method: 'PATCH' }),
    onSuccess: () => client.invalidateQueries({ queryKey: ['production-orders'] }),
  })

  return (
    <WorkspaceContent title="Manufacturing orders" description="Confirm awarded orders and follow production progress.">
      <RequestError error={orders.error || confirmation.error} />
      {orders.isPending && <p role="status">Loading orders…</p>}
      {orders.data?.length === 0 && <p className="rounded-xl border border-dashed border-line bg-white p-5">No manufacturing orders yet.</p>}
      {orders.data?.length > 0 && (
        <ul className="divide-y divide-line rounded-2xl border border-line bg-white">
          {orders.data.map((order) => {
            const userConfirmed = user.role === 'buyer' ? order.buyer_confirmed : order.workshop_confirmed
            return (
              <li key={order.id} className="flex flex-wrap items-center justify-between gap-4 p-5">
                <div>
                  <h2 className="font-semibold text-navy">Order #{order.id}</h2>
                  <p className="mt-1 text-sm text-muted">RFQ #{order.rfq_id} · <span className="capitalize">{order.status.replaceAll('-', ' ')}</span></p>
                  {order.status === 'awaiting-confirmation' && userConfirmed && <p className="mt-1 text-sm text-muted">Waiting for the other party to confirm.</p>}
                </div>
                <div className="flex flex-wrap gap-2">
                  {order.status === 'awaiting-confirmation' && !userConfirmed && (
                    <button type="button" className="btn btn-primary disabled:opacity-50" disabled={confirmation.isPending}
                      onClick={() => confirmation.mutate(order.id)} aria-label={`Confirm order #${order.id}`}>Confirm order</button>
                  )}
                  <Link className="btn btn-secondary" to={`/production/milestones?order=${order.id}`}>Production timeline</Link>
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </WorkspaceContent>
  )
}
