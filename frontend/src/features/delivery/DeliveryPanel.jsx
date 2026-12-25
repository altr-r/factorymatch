import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { acceptDelivery, createDelivery, listDeliveries, refreshDelivery } from './api.js'

const number = new Intl.NumberFormat('en-BD')

function displayDate(value) {
  return value ? new Date(value).toLocaleString() : 'Not recorded'
}

function DispatchForm({ order, options, scope, onRefresh }) {
  const [dispatchDate, setDispatchDate] = useState('')
  const [deliveredQty, setDeliveredQty] = useState('')
  const [reference, setReference] = useState('')
  const [error, setError] = useState('')
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: (body) => createDelivery(order.id, body, options),
    onSuccess: async () => {
      setDispatchDate('')
      setDeliveredQty('')
      setReference('')
      setError('')
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['deliveries', scope, order.id] }),
        onRefresh(),
      ])
    },
  })

  function submitForm(event) {
    event.preventDefault()
    const quantity = Number(deliveredQty)
    const date = new Date(dispatchDate)
    if (!dispatchDate || !Number.isInteger(quantity) || quantity <= 0 || !reference.trim() || Number.isNaN(date.getTime())) {
      setError('Enter a dispatch date, positive delivered quantity and delivery reference.')
      return
    }
    setError('')
    mutation.mutate({
      dispatch_date: date.toISOString(),
      delivered_quantity: quantity,
      delivery_reference: reference.trim(),
    })
  }

  return (
    <form className="grid gap-3 rounded-xl border border-line bg-cloud p-4 sm:grid-cols-4" onSubmit={submitForm}>
      <label className="text-sm font-medium">Dispatch date
        <input type="date" className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={dispatchDate} onChange={e => setDispatchDate(e.target.value)} required />
      </label>
      <label className="text-sm font-medium">Delivered quantity
        <input type="number" min="1" step="1" className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={deliveredQty} onChange={e => setDeliveredQty(e.target.value)} required />
      </label>
      <label className="text-sm font-medium">Delivery reference
        <input className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={reference} maxLength={255} onChange={e => setReference(e.target.value)} required />
      </label>
      <div className="flex items-end">
        <button className="btn btn-primary disabled:opacity-50" type="submit" disabled={mutation.isPending}>
          {mutation.isPending ? 'Creating shipment…' : 'Create shipment'}
        </button>
      </div>
      {error && <p role="alert" className="text-sm text-red-700 sm:col-span-4">{error}</p>}
      {mutation.isError && <p role="alert" className="text-sm text-red-700 sm:col-span-4">{mutation.error.message}</p>}
    </form>
  )
}

function AcceptanceForm({ order, delivery, options, scope }) {
  const [acceptance, setAcceptance] = useState('full')
  const [acceptedQty, setAcceptedQty] = useState('')
  const [issueNotes, setIssueNotes] = useState('')
  const [error, setError] = useState('')
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: (body) => acceptDelivery(order.id, delivery.id, body, options),
    onSuccess: async () => {
      setError('')
      setAcceptedQty('')
      setIssueNotes('')
      await queryClient.invalidateQueries({ queryKey: ['deliveries', scope, order.id] })
    },
  })
  function submit(event) {
    event.preventDefault()
    const body = { acceptance }
    if (acceptance === 'partial') {
      const quantity = Number(acceptedQty)
      if (!Number.isInteger(quantity) || quantity <= 0) {
        setError('Enter a positive accepted quantity.')
        return
      }
      body.accepted_quantity = quantity
    }
    if (acceptance === 'issue') {
      if (!issueNotes.trim()) {
        setError('Issue notes are required.')
        return
      }
      body.issue_notes = issueNotes.trim()
    }
    setError('')
    mutation.mutate(body)
  }
  return (
    <form className="mt-3 grid gap-3 rounded-lg bg-cloud p-3 sm:grid-cols-4" onSubmit={submit}>
      <label className="text-sm font-medium">Acceptance
        <select className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={acceptance} onChange={e => setAcceptance(e.target.value)}>
          <option value="full">Full Acceptance</option>
          <option value="partial">Partial Acceptance</option>
          <option value="issue">Reported Issue</option>
        </select>
      </label>
      {acceptance === 'partial' && <label className="text-sm font-medium">Accepted quantity
        <input type="number" min="1" step="1" className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={acceptedQty} onChange={e => setAcceptedQty(e.target.value)} />
      </label>}
      {acceptance === 'issue' && <label className="text-sm font-medium sm:col-span-2">Issue notes
        <textarea rows={2} className="mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2" value={issueNotes} onChange={e => setIssueNotes(e.target.value)} />
      </label>}
      <div className="flex items-end">
        <button type="submit" className="btn btn-primary disabled:opacity-50" disabled={mutation.isPending}>
          {mutation.isPending ? 'Saving…' : 'Record acceptance'}
        </button>
      </div>
      {error && <p role="alert" className="text-sm text-red-700 sm:col-span-4">{error}</p>}
      {mutation.isError && <p role="alert" className="text-sm text-red-700 sm:col-span-4">{mutation.error.message}</p>}
    </form>
  )
}

export default function DeliveryPanel({ order, user, options, scope }) {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: ['deliveries', scope, order.id],
    queryFn: ({ signal }) => listDeliveries(order.id, { ...options, signal }),
    retry: false,
  })
  const refresh = useMutation({
    mutationFn: (deliveryId) => refreshDelivery(order.id, deliveryId, options),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['deliveries', scope, order.id] }),
  })
  const summary = query.data
  const canDispatch = user.role === 'manufacturer' && order.status === 'in-production' && order.buyer_confirmed && order.workshop_confirmed

  return (
    <section className="space-y-4 rounded-2xl border border-line bg-white p-5" aria-label="Delivery and acceptance">
      <div>
        <p className="text-sm font-semibold text-brand-dark">Feature 4.4</p>
        <h2 className="mt-1 text-xl font-semibold text-navy">Delivery and acceptance</h2>
      </div>
      {query.isPending && <p role="status" className="text-sm">Loading deliveries…</p>}
      {query.isError && <p role="alert" className="text-sm text-red-700">{query.error.message}</p>}
      {summary && <>
        <dl className="grid gap-3 sm:grid-cols-4">
          <div className="rounded-xl bg-cloud p-3"><dt className="text-sm text-muted">Ordered</dt><dd className="mt-1 font-semibold">{number.format(summary.ordered_quantity)}</dd></div>
          <div className="rounded-xl bg-cloud p-3"><dt className="text-sm text-muted">Delivered</dt><dd className="mt-1 font-semibold">{number.format(summary.delivered_quantity)}</dd></div>
          <div className="rounded-xl bg-cloud p-3"><dt className="text-sm text-muted">Accepted</dt><dd className="mt-1 font-semibold">{number.format(summary.accepted_quantity)}</dd></div>
          <div className="rounded-xl bg-cloud p-3"><dt className="text-sm text-muted">Outstanding</dt><dd className="mt-1 font-semibold">{number.format(summary.outstanding_quantity)}</dd></div>
        </dl>
        {canDispatch && <DispatchForm order={order} options={options} scope={scope} onRefresh={() => query.refetch()} />}
        {summary.deliveries.length === 0 && <p className="rounded-lg border border-dashed border-line p-4 text-sm text-muted">No deliveries have been recorded.</p>}
        <ul className="space-y-3">
          {summary.deliveries.map(delivery => (
            <li key={delivery.id} className="rounded-xl border border-line p-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <h3 className="font-semibold text-navy">Delivery #{delivery.id}</h3>
                  <p className="mt-1 text-sm text-muted">Dispatch {displayDate(delivery.dispatch_date)} · {number.format(delivery.delivered_quantity)} units · Reference {delivery.delivery_reference}</p>
                </div>
                <button type="button" className="btn btn-secondary disabled:opacity-50" disabled={refresh.isPending} onClick={() => refresh.mutate(delivery.id)}>Refresh tracking</button>
              </div>
              <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-3">
                <div><dt className="text-muted">Courier status</dt><dd className="font-medium">{delivery.courier_status || 'Not available'}</dd></div>
                <div><dt className="text-muted">Tracking code</dt><dd className="font-medium">{delivery.tracking_code || 'Not available'}</dd></div>
                <div><dt className="text-muted">Booking</dt><dd className="font-medium">{delivery.booking_state}</dd></div>
              </dl>
              {delivery.tracking_message && <p className="mt-2 rounded-lg bg-cloud p-3 text-sm text-muted">{delivery.tracking_message}</p>}
              {delivery.acceptance_history?.length > 0 && <div className="mt-3 text-sm"><p className="font-medium text-navy">Acceptance history</p><ul className="mt-1 space-y-1 text-muted">{delivery.acceptance_history.map(row => <li key={row.id}>{row.acceptance} · {number.format(row.accepted_quantity)} units · {displayDate(row.created_at)}{row.issue_notes ? ` · ${row.issue_notes}` : ''}</li>)}</ul></div>}
              {user.role === 'buyer' && <AcceptanceForm order={order} delivery={delivery} options={options} scope={scope} />}
              {refresh.isError && <p role="alert" className="mt-2 text-sm text-red-700">{refresh.error.message}</p>}
            </li>
          ))}
        </ul>
      </>}
    </section>
  )
}
