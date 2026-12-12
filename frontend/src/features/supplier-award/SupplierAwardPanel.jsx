import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { requestRFQStatus } from '../rfq-status/api.js'
import { requestAward } from './api.js'

const money = new Intl.NumberFormat('en-BD', { style: 'currency', currency: 'BDT', maximumFractionDigits: 0 })
const date = (value) => value ? new Date(value).toLocaleString() : 'Not set'

export default function SupplierAwardPanel({ rfqId, user, accessToken, baseUrl }) {
  const client = useQueryClient()
  const [choice, setChoice] = useState(null)
  const ready = Boolean(accessToken && user?.id && ['buyer', 'manufacturer'].includes(user.role) && /^[1-9]\d*$/.test(String(rfqId)))
  const buyer = user?.role === 'buyer'
  const params = { rfqId, accessToken, baseUrl }
  const scope = [user?.id, String(rfqId), baseUrl || 'configured']
  const statusKey = ['rfq-status', ...scope]
  const compareKey = ['supplier-comparison', ...scope]
  const awardKey = ['supplier-award', ...scope]
  const status = useQuery({ queryKey: statusKey, queryFn: ({ signal }) => requestRFQStatus({ ...params, signal }), enabled: ready && buyer, retry: false, refetchInterval: 30_000 })
  const compare = useQuery({ queryKey: compareKey, queryFn: ({ signal }) => requestAward({ ...params, action: 'compare', signal }), enabled: ready && buyer && status.isSuccess, retry: false, refetchInterval: 30_000 })
  const award = useQuery({ queryKey: awardKey, queryFn: ({ signal }) => requestAward({ ...params, signal }), enabled: ready && (!buyer || status.data?.status === 'awarded'), retry: false, refetchInterval: 30_000 })
  const mutation = useMutation({
    mutationFn: (quotationId) => requestAward({ ...params, action: 'select', quotationId }),
    onSuccess: (data) => { client.setQueryData(awardKey, data); setChoice(null) },
    onSettled: () => Promise.all([statusKey, compareKey, awardKey].map(queryKey => client.invalidateQueries({ queryKey }))),
  })
  const result = award.data || mutation.data
  const rows = compare.data?.quotations || []
  const eligible = (q) => q.is_active && q.latest_version > 0 && q.quoted_total_bdt > 0 && q.proposed_quantity > 0 && q.lead_time_days > 0
  const canSelect = ready && buyer && status.isSuccess && !status.isFetching && compare.isSuccess && !compare.isFetching && ['open', 'closed'].includes(status.data?.status) && !result && !mutation.isPending
  const selected = rows.find(q => q.quotation_id === choice && eligible(q))
  function confirmAward() {
    if (canSelect && selected && window.confirm(`Award this RFQ to ${selected.manufacturer_name} for ${money.format(selected.quoted_total_bdt)}? This selection cannot be undone.`)) mutation.mutate(selected.quotation_id)
  }
  function refresh() {
    if (buyer) { status.refetch(); if (status.isSuccess) compare.refetch(); if (status.data?.status === 'awarded' || result) award.refetch() }
    else award.refetch()
  }
  const summary = mutation.data?.email_notifications
  return (
    <section aria-label="Supplier selection and award confirmation" className="mt-8 rounded-2xl border border-line bg-white p-6 sm:p-8">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div><p className="text-sm font-semibold text-brand-dark">Feature 3.4 · RFQ #{rfqId}</p><h2 className="mt-2 text-2xl font-semibold text-navy">{buyer ? 'Compare and select supplier' : 'Your quotation outcome'}</h2><p className="mt-2 text-sm text-muted">{buyer ? 'Review the latest offers and confirm one supplier.' : 'Check whether your quotation was selected.'}</p></div>
        {ready && <button type="button" className="btn btn-secondary" disabled={mutation.isPending} onClick={refresh}>Refresh</button>}
      </div>
      {!ready && <p className="mt-5 text-muted">An authenticated buyer or manufacturer and a valid RFQ are required.</p>}
      {ready && ((buyer && (status.isPending || (status.isSuccess && compare.isPending))) || ((!buyer || status.data?.status === 'awarded') && award.isPending && !result)) && <p className="mt-5 text-muted" role="status">Loading…</p>}
      {ready && buyer && (status.isError || compare.isError) && <p className="mt-5 rounded-lg bg-red-50 p-3 text-red-800" role="alert">{(status.error || compare.error).message}</p>}
      {ready && buyer && status.data && <p className="mt-5 text-sm font-semibold capitalize text-muted">RFQ status: {status.data.status}</p>}
      {ready && buyer && compare.isSuccess && <>
        <h3 className="mt-5 text-lg font-semibold text-navy">{compare.data.rfq_title}</h3>
        <p className="mt-2 text-sm text-muted">{compare.data.manufacturer_count} manufacturers · {compare.data.active_count} active offers</p>
        {!rows.length && <p className="mt-4 rounded-xl bg-cloud p-4 text-muted">No quotations received yet.</p>}
        {rows.length > 0 && <div className="mt-4 overflow-x-auto"><table className="w-full min-w-[640px] text-left text-sm"><caption className="sr-only">Latest quotation from each manufacturer</caption><thead className="border-b border-line bg-cloud text-navy"><tr>{['Select', 'Manufacturer', 'Total', 'Quantity', 'Lead time', 'Valid until', 'Conditions', 'Status'].map(label => <th scope="col" className="p-3" key={label}>{label}</th>)}</tr></thead><tbody>{rows.map(q => <tr className="border-b border-line" key={q.quotation_id}>
          <td className="p-3"><input type="radio" name={`award-${rfqId}`} aria-label={`Select ${q.manufacturer_name}`} checked={choice === q.quotation_id} disabled={!canSelect || !eligible(q)} onChange={() => setChoice(q.quotation_id)} /></td>
          <td className="p-3 font-semibold text-navy">{q.manufacturer_name}<span className="block text-xs text-muted">Version {q.latest_version} · #{q.quotation_id}</span>{result?.award?.quotation_id === q.quotation_id && <span className="block text-success">Selected</span>}</td><td className="p-3 font-semibold">{money.format(q.quoted_total_bdt)}</td><td className="p-3">{q.proposed_quantity}</td><td className="p-3">{q.lead_time_days} days</td><td className="p-3">{date(q.valid_until)}</td><td className="p-3 break-words">{q.conditions || '—'}</td><td className="p-3 capitalize">{q.status}</td>
        </tr>)}</tbody></table></div>}
        {['open', 'closed'].includes(status.data?.status) && !result && <div className="mt-6 flex flex-wrap items-center gap-3"><button type="button" className="btn btn-primary disabled:opacity-50" disabled={!canSelect || !selected} onClick={confirmAward}>{mutation.isPending ? 'Confirming…' : 'Confirm supplier award'}</button><p className="text-sm text-muted">{selected ? `Selected: ${selected.manufacturer_name}` : 'Select a valid active quotation.'} Award confirmation may trigger email notifications.</p></div>}
        {status.data && !['open', 'closed', 'awarded'].includes(status.data.status) && <p className="mt-4 text-muted">This RFQ cannot receive a supplier award in its current status.</p>}
      </>}
      {ready && award.isError && !result && <p className="mt-5 rounded-lg bg-cloud p-4 text-muted" role="status">{award.error.status === 404 ? 'No award outcome is available for this RFQ or account.' : award.error.message}</p>}
      {ready && result && <div className="mt-6 rounded-xl border border-line bg-cloud p-5" role="status"><h3 className={`font-semibold ${result.outcome === 'not_selected' ? 'text-navy' : 'text-success'}`}>{result.outcome === 'not_selected' ? 'Your quotation was not selected' : result.outcome === 'selected' ? 'Your quotation was selected' : 'Supplier award confirmed'}</h3>{result.award && <p className="mt-2 text-navy">{result.manufacturer_name} · Award #{result.award.id} · Quotation #{result.award.quotation_id} · {date(result.award.created_at)}</p>}<p className="mt-2 text-sm text-muted">{result.outcome === 'not_selected' ? 'Other suppliers’ award details are private.' : 'The recorded selection is final.'}</p></div>}
      {mutation.isError && <p role="alert" className="mt-4 rounded-lg bg-red-50 p-3 text-red-800">{mutation.error.message}</p>}
      {summary && <p role="status" className="mt-4 rounded-lg bg-cloud p-3 text-sm text-navy">Email notifications: {summary.status} · Provider accepted: {summary.accepted} · Failed: {summary.failed}. Acceptance does not confirm inbox delivery.</p>}
    </section>
  )
}
