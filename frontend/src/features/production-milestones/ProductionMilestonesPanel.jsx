import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listMilestones, saveMilestone } from './api.js'
import { listOrders } from '../orders/api.js'
import InspectionPanel from '../quality-inspections/InspectionPanel.jsx'
import { localDateTime } from '../../services/dates.js'
import SampleApproval from '../orders/SampleApproval.jsx'
import DeliveryPanel from '../delivery/DeliveryPanel.jsx'

const labels = { planned: 'Planned', 'in-progress': 'In progress', done: 'Done', overdue: 'Overdue' }
const colors = { planned: 'bg-cloud text-muted', 'in-progress': 'bg-blue-50 text-brand-dark', done: 'bg-emerald-50 text-success', overdue: 'bg-amber-50 text-warning' }
const inputClass = 'mt-1 block w-full rounded-lg border border-line bg-white px-3 py-2.5 disabled:bg-cloud'
const buttonClass = 'btn btn-secondary disabled:opacity-50 disabled:cursor-not-allowed'

function displayDate(value) {
  return value ? new Date(value).toLocaleString() : 'Not recorded'
}

function MilestoneForm({ item, onSave, onCancel, pending, orderSampleRequired }) {
  const [stage, setStage] = useState(item?.stage || '')
  const [target, setTarget] = useState(localDateTime(item?.target_date))
  const [status, setStatus] = useState(item?.status || 'planned')
  const [evidence, setEvidence] = useState(item?.evidence || '')
  const [sample, setSample] = useState(false)
  const [error, setError] = useState('')
  const done = item?.status === 'done'
  const allowed = item?.status === 'in-progress' ? ['in-progress', 'done'] : done ? ['done'] : ['planned', 'in-progress', 'done']
  function submit(event) {
    event.preventDefault()
    const date = new Date(target)
    if (!done && (!stage.trim() || Number.isNaN(date.getTime()))) {
      setError('Enter a stage and valid target date.')
      return
    }
    setError('')
    // Completed milestones allow evidence corrections only. Do not send locked fields.
    const body = { evidence: evidence.trim() }
    if (!done) {
      if (!item || stage.trim() !== item.stage) body.stage = stage.trim()
      if (!item || target !== localDateTime(item.target_date)) body.target_date = date.toISOString()
    }
    if (item && status !== item.status) body.status = status
    if (!item) body.requires_sample_approval = sample
    onSave(body)
  }
  return (
    <form className="space-y-4 rounded-xl border border-line bg-white p-4" onSubmit={submit}>
      <h3 className="font-semibold text-navy">{item ? 'Edit milestone' : 'Add production milestone'}</h3>
      <fieldset disabled={pending} className="grid gap-4 sm:grid-cols-2">
        <label className="text-sm font-medium">Stage<input className={inputClass} value={stage} onChange={e => setStage(e.target.value)} maxLength={120} required disabled={done} /></label>
        <label className="text-sm font-medium">Target date and time (local)<input className={inputClass} type="datetime-local" value={target} onChange={e => setTarget(e.target.value)} required disabled={done} /></label>
        {item ? <label className="text-sm font-medium">Progress status<select className={inputClass} value={status} onChange={e => setStatus(e.target.value)} disabled={done}>{allowed.map(s => <option key={s} value={s}>{labels[s]}</option>)}</select></label> : orderSampleRequired ? <p className="text-sm text-warning sm:col-span-2">This order requires an approved sample, so every milestone is gated.</p> : <label className="flex items-center gap-2 text-sm sm:col-span-2"><input type="checkbox" checked={sample} onChange={e => setSample(e.target.checked)} /> Requires sample approval before progress</label>}
        <label className="text-sm font-medium sm:col-span-2">Evidence (optional text)<textarea className={inputClass} rows={3} maxLength={2000} value={evidence} onChange={e => setEvidence(e.target.value)} /></label>
      </fieldset>
      {item && (orderSampleRequired || item.requires_sample_approval) && <p className="text-sm text-warning">Progress requires approval of the latest sample.</p>}
      {error && <p role="alert" className="text-sm text-red-700">{error}</p>}
      <div className="flex flex-wrap gap-2"><button className="btn btn-primary disabled:opacity-50" disabled={pending} type="submit">{pending ? 'Saving…' : 'Save milestone'}</button><button className={buttonClass} disabled={pending} type="button" onClick={onCancel}>Cancel</button></div>
    </form>
  )
}

function Timeline({ order, user, options, scope, onRefreshOrders }) {
  const [editor, setEditor] = useState(null)
  const queryClient = useQueryClient()
  const key = ['production-milestones', scope, order.id]
  const timeline = useQuery({ queryKey: key, queryFn: ({ signal }) => listMilestones(order.id, { ...options, signal }), retry: false, refetchInterval: 60000 })
  const mutation = useMutation({
    mutationFn: ({ id, body }) => saveMilestone(order.id, id, body, options),
    onSuccess: async () => { setEditor(null); await queryClient.invalidateQueries({ queryKey: key }); onRefreshOrders() },
  })
  const rows = timeline.data || []
  const completed = rows.filter(m => m.status === 'done').length
  const percent = rows.length ? Math.round(100 * completed / rows.length) : 0
  const canWrite = user.role === 'manufacturer' && order.buyer_confirmed && order.workshop_confirmed && order.status === 'in-production'
  function openEditor(value) { mutation.reset(); setEditor(value) }
  return (
    <section className="space-y-4 rounded-2xl border border-line bg-white p-5 sm:p-6" aria-label="Production timeline">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div><p className="text-sm font-semibold text-brand-dark">Order #{order.id}</p><h2 className="mt-1 text-2xl font-semibold text-navy">Production timeline</h2><p className="mt-1 text-sm text-muted">Order status: {order.status} · {user.role === 'buyer' ? 'Read-only buyer view' : 'Manufacturer view'}</p></div>
        <button type="button" className={buttonClass} disabled={timeline.isFetching || mutation.isPending} onClick={() => { timeline.refetch(); onRefreshOrders() }}>Refresh</button>
      </div>
      {user.role === 'manufacturer' && !canWrite && <p className="rounded-lg bg-cloud p-3 text-sm text-muted">Editing requires both parties to confirm the order and its status to be in-production.</p>}
      <InspectionPanel order={order} user={user} options={options} scope={scope} />
      <DeliveryPanel order={order} user={user} options={options} scope={scope} />
      {timeline.isPending ? <p role="status">Loading milestones…</p> : timeline.isError ? <p role="alert" className="rounded-lg bg-red-50 p-3 text-red-800">{timeline.error.message}</p> : <>
        <div className="rounded-xl bg-cloud p-4"><div className="flex flex-wrap justify-between gap-2 text-sm"><span className="font-medium">{completed} of {rows.length} stages completed</span><strong className="text-navy">{percent}%</strong></div><progress className="mt-2 h-3 w-full accent-brand" max={100} value={percent} aria-label="Production progress" /><p className="mt-1 text-xs text-muted">{rows.filter(m => m.effective_status === 'overdue').length} overdue · Progress counts stages, not effort.</p></div>
        {(order.sample_required || rows.some((item) => item.requires_sample_approval)) && <SampleApproval order={order} user={user} options={options} />}
        {canWrite && editor === null && <button className="btn btn-primary" type="button" onClick={() => openEditor('new')}>Add milestone</button>}
        {mutation.isSuccess && <p role="status" className="text-sm text-success">Milestone saved successfully.</p>}
        {mutation.isError && <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-800">{mutation.error.message}</p>}
        {canWrite && editor === 'new' && <MilestoneForm orderSampleRequired={order.sample_required} pending={mutation.isPending} onCancel={() => openEditor(null)} onSave={body => mutation.mutate({ body })} />}
        {rows.length === 0 && <p className="rounded-lg border border-dashed border-line p-5 text-muted">No production milestones have been recorded yet.</p>}
        <ol className="space-y-3">
          {rows.map(item => <li key={item.id} className="rounded-xl border border-line p-4">
            <div className="flex flex-wrap items-start justify-between gap-3"><div className="min-w-0"><p className="text-xs text-muted">Milestone #{item.id}</p><h3 className="mt-1 break-words text-lg font-semibold text-navy">{item.stage}</h3></div><span className={`rounded-full px-3 py-1 text-sm font-semibold ${colors[item.effective_status] || 'bg-cloud text-muted'}`}>{labels[item.effective_status] || item.effective_status}</span></div>
            {item.effective_status === 'overdue' && <p className="mt-2 text-sm text-warning">Target exceeded · Underlying status: {labels[item.status]}</p>}
            <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-3"><div><dt className="text-muted">Target date</dt><dd>{displayDate(item.target_date)}</dd></div><div><dt className="text-muted">Actual progress date</dt><dd>{displayDate(item.actual_date)}</dd></div><div><dt className="text-muted">Last updated</dt><dd>{displayDate(item.updated_at)}</dd></div></dl>
            {!order.sample_required && item.requires_sample_approval && <p className="mt-3 text-sm text-warning">Progression requires an approved sample.</p>}
            <div className="mt-3 rounded-lg bg-cloud p-3 text-sm"><p className="font-medium text-navy">Evidence</p><p className="mt-1 whitespace-pre-wrap break-words text-muted">{item.evidence || 'No evidence recorded.'}</p></div>
            {canWrite && editor === null && <button type="button" className={`${buttonClass} mt-3`} onClick={() => openEditor(item.id)}>{item.status === 'done' ? 'Edit evidence' : 'Update milestone'}</button>}
            {canWrite && editor === item.id && <div className="mt-3"><MilestoneForm key={item.id} item={item} orderSampleRequired={order.sample_required} pending={mutation.isPending} onCancel={() => openEditor(null)} onSave={body => mutation.mutate({ id: item.id, body })} /></div>}
          </li>)}
        </ol>
      </>}
    </section>
  )
}

export default function ProductionMilestonesPanel({ user, accessToken, baseUrl, initialOrder = '' }) {
  const [selected, setSelected] = useState(initialOrder)
  const scope = `${baseUrl || import.meta.env.VITE_API_URL || ''}:${user.id}:${user.role}`
  const options = { accessToken, baseUrl }
  const orders = useQuery({ queryKey: ['production-orders', scope], queryFn: ({ signal }) => listOrders({ ...options, signal }), retry: false })
  const order = orders.data?.find(o => String(o.id) === selected)
  return <div className="mx-auto w-full max-w-5xl space-y-5">
    <header><p className="text-sm font-semibold text-brand-dark">Production</p><h1 className="mt-2 text-3xl font-semibold text-navy">Production milestones</h1><p className="mt-2 text-muted">Track manufacturing stages, target dates and recorded progress.</p></header>
    <section className="rounded-2xl border border-line bg-white p-5"><div className="flex flex-wrap items-end gap-3"><label className="min-w-0 flex-1 text-sm font-medium">Manufacturing order<select className={inputClass} value={selected} disabled={orders.isPending || orders.isError} onChange={e => setSelected(e.target.value)}><option value="">Select an order</option>{!orders.isError && orders.data?.map(o => <option value={o.id} key={o.id}>Order #{o.id} · {o.status}</option>)}</select></label><button className={buttonClass} type="button" disabled={orders.isFetching} onClick={() => orders.refetch()}>Refresh orders</button></div>
      {orders.isPending && <p role="status" className="mt-3 text-sm text-muted">Loading orders…</p>}{orders.isError && <p role="alert" className="mt-3 text-red-700">{orders.error.message}</p>}{orders.isSuccess && orders.data.length === 0 && <p className="mt-3 text-sm text-muted">No manufacturing orders available.</p>}
    </section>
    {orders.isSuccess && selected && !order && <p role="alert" className="text-sm text-red-800">That order is unavailable to your account.</p>}
    {!orders.isError && order && <Timeline key={order.id} order={order} user={user} options={options} scope={scope} onRefreshOrders={orders.refetch} />}
  </div>
}
