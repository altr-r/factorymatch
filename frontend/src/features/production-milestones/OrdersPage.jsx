import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useToast } from '../../components/toast-context.js'
import { useAuth } from '../../context/useAuth.js'
import { request } from '../../services/api.js'
import { displayDate } from '../../services/dates.js'
import { getOrder, listOrders } from './api.js'

const money = new Intl.NumberFormat('en-BD', { style: 'currency', currency: 'BDT', maximumFractionDigits: 0 })

function parseSnapshot(value) {
  if (!value) return null
  try {
    const parsed = JSON.parse(value)
    return parsed && typeof parsed === 'object' ? parsed : null
  } catch {
    return null
  }
}

function DetailRow({ label, children }) {
  return (
    <div className="grid gap-1 border-b border-line py-3 last:border-b-0 sm:grid-cols-[180px_1fr] sm:gap-4">
      <dt className="text-sm font-medium text-muted">{label}</dt>
      <dd className="break-words text-sm text-navy">{children || 'Not recorded'}</dd>
    </div>
  )
}

function OrderReview({ orderId, token, user, onConfirm, confirming }) {
  const detail = useQuery({
    queryKey: ['manufacturing-order', orderId],
    queryFn: ({ signal }) => getOrder(orderId, { accessToken: token, signal }),
    retry: false,
  })
  if (detail.isPending) return <p role="status" className="p-5 text-sm text-muted">Loading order details…</p>
  if (detail.error) return <div className="p-5"><RequestError error={detail.error} /></div>
  const order = detail.data
  const snapshot = parseSnapshot(order.specification_snapshot)
  const userConfirmed = user.role === 'buyer' ? order.buyer_confirmed : order.workshop_confirmed
  return (
    <div className="border-t border-line bg-cloud/60 p-5">
      <dl>
        <DetailRow label="RFQ">{order.rfq_title} (#{order.rfq_id})</DetailRow>
        <DetailRow label="Buyer">{order.buyer_name}</DetailRow>
        <DetailRow label="Manufacturer">{order.workshop_name}</DetailRow>
        <DetailRow label="Total price">{money.format(order.price_bdt)}</DetailRow>
        <DetailRow label="Quantity">{order.quantity}</DetailRow>
        <DetailRow label="Quotation">Version {order.quotation_version} · {order.lead_time_days} days lead time</DetailRow>
        <DetailRow label="Conditions">{order.conditions}</DetailRow>
        <DetailRow label="Delivery">{order.delivery_requirements}</DetailRow>
        <DetailRow label="Agreed delivery">{order.agreed_delivery_date ? `${displayDate(order.agreed_delivery_date)} · ${order.lead_time_days} days from award` : ''}</DetailRow>
        <DetailRow label="Sample">{order.sample_required ? 'Required before production progresses' : 'Not required'}</DetailRow>
        <DetailRow label="Buyer confirmation">{order.buyer_confirmed ? 'Confirmed' : 'Waiting'}</DetailRow>
        <DetailRow label="Manufacturer confirmation">{order.workshop_confirmed ? 'Confirmed' : 'Waiting'}</DetailRow>
      </dl>
      <section aria-label="Awarded specification" className="mt-5 rounded-xl border border-line bg-white p-4">
        <h3 className="font-semibold text-navy">Awarded specification</h3>
        {!snapshot && <p className="mt-2 text-sm text-muted">Specification snapshot was not recorded for this order.</p>}
        {snapshot && (
          <>
            <dl className="mt-2">
              <DetailRow label="Process">{snapshot.rfq?.process}</DetailRow>
              <DetailRow label="Material">{snapshot.rfq?.material}</DetailRow>
              <DetailRow label="Dimensions">{snapshot.rfq?.dimensions}</DetailRow>
              <DetailRow label="Tolerances">{snapshot.rfq?.tolerances}</DetailRow>
              <DetailRow label="Instructions">{snapshot.rfq?.special_instructions}</DetailRow>
            </dl>
            <h4 className="mt-4 text-sm font-semibold text-navy">Drawings</h4>
            {snapshot.drawings?.length > 0 ? (
              <ul className="mt-2 space-y-1 text-sm text-muted">
                {snapshot.drawings.map((drawing) => <li key={drawing.id}>{drawing.name} · Revision {drawing.revision}</li>)}
              </ul>
            ) : <p className="mt-2 text-sm text-muted">No drawings were attached at award.</p>}
          </>
        )}
      </section>
      {order.status === 'awaiting-confirmation' && !userConfirmed && (
        <button type="button" className="btn btn-primary mt-5 transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
          disabled={confirming} onClick={() => onConfirm(order.id)}>
          {confirming ? 'Confirming…' : 'Confirm this order'}
        </button>
      )}
      {order.status === 'awaiting-confirmation' && userConfirmed && (
        <p className="mt-5 text-sm text-muted">You have confirmed. Waiting for the other party before production tracking begins.</p>
      )}
      {order.status === 'in-production' && (
        <Link className="btn btn-secondary mt-5" to={`/production/milestones?order=${order.id}`}>Open production timeline</Link>
      )}
    </div>
  )
}

export default function OrdersPage() {
  const { user, token } = useAuth()
  const client = useQueryClient()
  const notify = useToast()
  const [params] = useSearchParams()
  const initialOrder = Number(params.get('order')) || null
  const [expanded, setExpanded] = useState(initialOrder)
  const orders = useQuery({
    queryKey: ['production-orders', user.id],
    queryFn: ({ signal }) => listOrders({ accessToken: token, signal }),
    refetchInterval: 30_000,
  })
  const confirmation = useMutation({
    mutationFn: (id) => request(`/api/orders/${id}/confirm`, { method: 'PATCH' }),
    onSuccess: (_data, id) => {
      notify(`Order #${id} confirmed.`)
      return Promise.all([
        client.invalidateQueries({ queryKey: ['production-orders'] }),
        client.invalidateQueries({ queryKey: ['manufacturing-order', id] }),
      ])
    },
  })

  return (
    <WorkspaceContent title="Manufacturing orders" description="Review awarded orders, confirm acceptance, and follow production after both parties confirm.">
      <RequestError error={orders.error || confirmation.error} />
      {orders.isPending && <p role="status">Loading orders…</p>}
      {orders.data?.length === 0 && <p className="rounded-xl border border-dashed border-line bg-white p-5">No manufacturing orders yet.</p>}
      {orders.data?.length > 0 && (
        <ul className="divide-y divide-line overflow-hidden rounded-2xl border border-line bg-white">
          {orders.data.map((order) => {
            const isExpanded = expanded === order.id
            const confirming = confirmation.isPending && confirmation.variables === order.id
            return (
              <li key={order.id}>
                <div className="flex flex-wrap items-center justify-between gap-4 p-5">
                  <div>
                    <h2 className="font-semibold text-navy">Order #{order.id}</h2>
                    <p className="mt-1 text-sm text-muted">
                      RFQ #{order.rfq_id} · {money.format(order.price_bdt)} · {order.quantity} units ·{' '}
                      <span className="capitalize">{order.status.replaceAll('-', ' ')}</span>
                    </p>
                    <p className="mt-1 text-sm text-muted">
                      Buyer {order.buyer_confirmed ? 'confirmed' : 'waiting'} · Manufacturer {order.workshop_confirmed ? 'confirmed' : 'waiting'}
                      {order.agreed_delivery_date ? ` · Delivery ${displayDate(order.agreed_delivery_date)}` : ''}
                    </p>
                  </div>
                  <button type="button" className="btn btn-secondary transition-transform duration-150 ease-out active:scale-[0.97] motion-reduce:transition-none"
                    aria-expanded={isExpanded} onClick={() => setExpanded(isExpanded ? null : order.id)}>
                    {isExpanded ? 'Hide review' : 'Review order'}
                  </button>
                </div>
                {isExpanded && (
                  <OrderReview orderId={order.id} token={token} user={user}
                    confirming={confirming} onConfirm={(id) => confirmation.mutate(id)} />
                )}
              </li>
            )
          })}
        </ul>
      )}
    </WorkspaceContent>
  )
}
