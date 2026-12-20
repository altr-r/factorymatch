import { useState } from 'react'
import { getBuyerQuotationHistory } from '../../services/api.js'
import QuotationHistory from '../quotation-revision/QuotationHistory.jsx'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import { useToast } from '../../components/toast-context.js'
import { displayDateTime } from '../../services/dates.js'
import { requestRFQStatus } from '../rfq-status/api.js'
import { buyerRFQKey, buyerRFQsKey } from '../rfq-status/rfqQueries.js'
import { requestAward } from './api.js'

const money = new Intl.NumberFormat('en-BD', { style: 'currency', currency: 'BDT', maximumFractionDigits: 0 })
const comparisonFields = [
  ['Total price', (quote) => money.format(quote.quoted_total_bdt)],
  ['Quantity', (quote) => quote.proposed_quantity],
  ['Lead time', (quote) => `${quote.lead_time_days} days`],
  ['Valid until', (quote) => displayDateTime(quote.valid_until)],
  ['Conditions', (quote) => quote.conditions || 'None'],
  ['Status', (quote) => quote.status],
]

function eligible(quote) {
  return quote.is_active && quote.latest_version > 0 && quote.quoted_total_bdt > 0 &&
    quote.proposed_quantity > 0 && quote.lead_time_days > 0
}

function QuotationComparison({ rows, choice, canSelect, setChoice, awardedQuotation, rfqId }) {
  return (
    <div className="overflow-x-auto rounded-xl border border-line">
      <table className="w-full border-collapse text-left text-sm">
        <caption className="sr-only">Latest quotation from each workshop</caption>
        <thead className="bg-cloud text-navy">
          <tr>
            <th scope="col" className="sticky left-0 min-w-28 border-r border-line bg-cloud p-3">Offer</th>
            {rows.map((quote) => (
              <th scope="col" key={quote.quotation_id} className="min-w-44 border-r border-line p-3 align-top">
                {quote.manufacturer_name}
                <span className="mt-1 block text-xs font-normal">Version {quote.latest_version}</span>
                {quote.quotation_id === awardedQuotation && <span className="mt-1 block text-success">Selected supplier</span>}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {comparisonFields.map(([label, display]) => (
            <tr key={label}>
              <th scope="row" className="sticky left-0 border-r border-line bg-white p-3 font-semibold text-navy">{label}</th>
              {rows.map((quote) => <td key={quote.quotation_id} className="max-w-xs break-words border-r border-line p-3 align-top">{display(quote)}</td>)}
            </tr>
          ))}
          {canSelect && (
            <tr>
              <th scope="row" className="sticky left-0 border-r border-line bg-white p-3 font-semibold text-navy">Select supplier</th>
              {rows.map((quote) => (
                <td key={quote.quotation_id} className="border-r border-line p-3">
                  <label className="flex items-center gap-2">
                    <input className="h-4 w-4 accent-brand" type="radio" name={`award-${rfqId}`} disabled={!eligible(quote)}
                      aria-label={`Select ${quote.manufacturer_name}`} checked={choice === quote.quotation_id}
                      onChange={() => setChoice(quote.quotation_id)} />
                    {eligible(quote) ? 'Select' : 'Ineligible'}
                  </label>
                </td>
              ))}
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}

export default function SupplierAwardPanel({ rfqId, user, accessToken, baseUrl }) {
  const client = useQueryClient()
  const [choice, setChoice] = useState(null)
  const [reviewingAward, setReviewingAward] = useState(false)
  const [sampleRequired, setSampleRequired] = useState(false)
  const notify = useToast()
  const buyer = user?.role === 'buyer'
  const ready = Boolean(accessToken && user?.id && (buyer || user?.role === 'manufacturer') && /^[1-9]\d*$/.test(String(rfqId)))
  const params = { rfqId, accessToken, baseUrl }
  const scope = [user?.id, String(rfqId), baseUrl || 'configured']
  const statusKey = ['rfq-status', ...scope]
  const compareKey = ['supplier-comparison', ...scope]
  const awardKey = ['supplier-award', ...scope]
  const status = useQuery({
    queryKey: statusKey, queryFn: ({ signal }) => requestRFQStatus({ ...params, signal }),
    enabled: ready && buyer, retry: false, refetchInterval: 30_000,
  })
  const compare = useQuery({
    queryKey: compareKey, queryFn: ({ signal }) => requestAward({ ...params, action: 'compare', signal }),
    enabled: ready && buyer && status.isSuccess, retry: false, refetchInterval: 30_000,
  })
  const history = useQuery({
    queryKey: ['quotation-history', 'buyer', ...scope],
    queryFn: ({ signal }) =>
      getBuyerQuotationHistory(rfqId, { signal, accessToken, baseUrl }),
    enabled: ready && buyer && status.isSuccess,
    retry: false,
    refetchInterval: 30_000,
  })

  const award = useQuery({
    queryKey: awardKey, queryFn: ({ signal }) => requestAward({ ...params, signal }),
    enabled: ready && (!buyer || status.data?.status === 'awarded'), retry: false, refetchInterval: 30_000,
  })
  const mutation = useMutation({
    mutationFn: ({ quotationId, sampleRequired }) => requestAward({ ...params, action: 'select', quotationId, sampleRequired }),
    onSuccess: (saved) => { client.setQueryData(awardKey, saved); setChoice(null); setReviewingAward(false); setSampleRequired(false); notify('Supplier award confirmed.') },
    onSettled: () => Promise.all([
      statusKey, compareKey, awardKey, buyerRFQKey(user.id, rfqId), buyerRFQsKey(user.id), ['production-orders'],
    ].map((queryKey) => client.invalidateQueries({ queryKey }))),
  })
  const result = award.data || mutation.data
  const rows = compare.data?.quotations || []
  const canAward = ['open', 'closed'].includes(status.data?.status) && !result
  const canSelect = canAward && status.isSuccess && compare.isSuccess && !mutation.isPending
  const selected = rows.find((quote) => quote.quotation_id === choice && eligible(quote))
  const summary = mutation.data?.email_notifications

  function confirmAward() {
    if (canSelect && selected) mutation.mutate({ quotationId: selected.quotation_id, sampleRequired })
  }

  return (
    <section aria-label="Supplier selection and award confirmation" className="mt-6 space-y-4 rounded-2xl border border-line bg-white p-5 sm:p-7">
      <div>
        <h2 className="text-xl font-semibold text-navy">{buyer ? compare.data?.rfq_title || 'Compare and select supplier' : 'Your quotation outcome'}</h2>
        {buyer && status.data && <p className="mt-1 text-sm text-muted">RFQ status <strong className="capitalize">{status.data.status}</strong></p>}
      </div>
      {!ready && <p>Sign in with an eligible account and open a valid RFQ.</p>}
      {ready && ((buyer && (status.isPending || (status.isSuccess && compare.isPending))) ||
        ((!buyer || status.data?.status === 'awarded') && award.isPending && !result)) && <p role="status">Loading offers and award details…</p>}
      <RequestError error={status.error || compare.error || mutation.error || (buyer || award.error?.status !== 404 ? award.error : null)} />
      {!buyer && award.error?.status === 404 && <p className="text-sm text-muted">No award outcome is available for this RFQ and account.</p>}
      {buyer && compare.isSuccess && (
        rows.length === 0
          ? <p className="rounded-xl bg-cloud p-4 text-muted">No quotations received yet.</p>
          : <QuotationComparison rows={rows} choice={choice} canSelect={canSelect} setChoice={setChoice}
              awardedQuotation={result?.award?.quotation_id} rfqId={rfqId} />
      )}
      {ready && buyer && status.isSuccess && (
        <QuotationHistory
          query={history}
          workshopNames={new Map(
            rows.map((quote) => [quote.workshop_id, quote.manufacturer_name])
          )}
        />
      )}
      {buyer && canAward && rows.some(eligible) && !reviewingAward && (
        <button type="button" className="btn btn-primary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
          disabled={!canSelect || !selected} onClick={() => setReviewingAward(true)}>
          Review supplier award
        </button>
      )}
      {buyer && canAward && reviewingAward && selected && (
        <div className="rounded-xl border border-line bg-cloud p-5" role="group" aria-label="Confirm supplier award">
          <h3 className="font-semibold text-navy">Award this RFQ to {selected.manufacturer_name}?</h3>
          <p className="mt-2 text-sm text-muted">
            {money.format(selected.quoted_total_bdt)} · {selected.proposed_quantity} units · {selected.lead_time_days} days lead time.
            The selection is final and creates a manufacturing order for both parties to review.
          </p>
          <label className="mt-4 flex items-start gap-2 text-sm text-navy">
            <input type="checkbox" className="mt-0.5 h-4 w-4 shrink-0 accent-brand" checked={sampleRequired}
              disabled={mutation.isPending} onChange={(event) => setSampleRequired(event.target.checked)} />
            <span>Require an approved sample before production progresses.
              <span className="mt-0.5 block text-muted">The manufacturer sees this before confirming the order. It cannot be changed after award.</span>
            </span>
          </label>
          <div className="mt-4 flex flex-wrap gap-2">
            <button type="button" className="btn btn-primary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
              disabled={!canSelect || mutation.isPending} onClick={confirmAward}>
              {mutation.isPending ? 'Confirming award…' : 'Confirm award'}
            </button>
            <button type="button" className="btn btn-secondary transition-transform duration-150 ease-out active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
              disabled={mutation.isPending} onClick={() => setReviewingAward(false)}>
              Back
            </button>
          </div>
        </div>
      )}
      {result && (
        <div className="space-y-2 rounded-xl bg-cloud p-5" role="status">
          <h3 className="font-semibold text-navy">
            {result.outcome === 'not_selected' ? 'Your quotation was not selected' :
              result.outcome === 'selected' ? 'Your quotation was selected' : 'Supplier award confirmed'}
          </h3>
          {result.award && <p>{result.manufacturer_name} · Quotation #{result.award.quotation_id} · {displayDateTime(result.award.created_at)}</p>}
          {result.order_id && <Link className="text-link" to={`/orders?order=${result.order_id}`}>View manufacturing order #{result.order_id}</Link>}
          {buyer && result.award && !result.order_id && (
            <button type="button" className="btn btn-secondary" disabled={mutation.isPending}
              onClick={() => mutation.mutate({ quotationId: result.award.quotation_id })}>Create manufacturing order</button>
          )}
        </div>
      )}
      {summary && <p className="text-sm text-muted" role="status">Email notifications {summary.status.replaceAll('_', ' ')} · Provider accepted {summary.accepted} · Failed {summary.failed}</p>}
    </section>
  )
}
