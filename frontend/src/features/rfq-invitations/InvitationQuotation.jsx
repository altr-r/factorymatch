import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import {
  getInvitationQuotation,
  submitInvitationQuotation,
  withdrawInvitationQuotation,
  getManufacturerQuotationHistory,
} from '../../services/api.js'
import { displayDateTime, localDateTime } from '../../services/dates.js'
import QuotationHistory from '../quotation-revision/QuotationHistory.jsx'

const inputs = [
  ['price_bdt', 'Total price (BDT)'],
  ['quantity', 'Offered quantity'],
  ['lead_time_days', 'Lead time (days)'],
]

const currency = new Intl.NumberFormat('en-BD', {
  style: 'currency',
  currency: 'BDT',
  maximumFractionDigits: 0,
})

export default function InvitationQuotation({ invitation, manufacturerId }) {
  const client = useQueryClient()
  const [confirmingVersion, setConfirmingVersion] = useState(null)
  const key = ['invitation-quotation', manufacturerId, invitation.id]

  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => getInvitationQuotation(invitation.id, { signal }),
    refetchInterval: 30_000,
  })

  const history = useQuery({
    queryKey: ['quotation-history', 'manufacturer', manufacturerId, invitation.id],
    queryFn: ({ signal }) =>
      getManufacturerQuotationHistory(invitation.id, { signal }),
    refetchInterval: 30_000,
  })

  function refreshQuotations() {
    return Promise.all([
      client.invalidateQueries({ queryKey: key }),
      client.invalidateQueries({ queryKey: ['quotation-history'] }),
      client.invalidateQueries({ queryKey: ['supplier-comparison'] }),
    ])
  }

  const mutation = useMutation({
    mutationFn: (body) => submitInvitationQuotation(invitation.id, body),
    onSuccess: (saved) => {
      client.setQueryData(key, saved)
      setConfirmingVersion(null)
    },
    onSettled: refreshQuotations,
  })

  const withdrawal = useMutation({
    mutationFn: (version) => withdrawInvitationQuotation(invitation.id, version),
    onSuccess: (saved) => {
      client.setQueryData(key, saved)
      setConfirmingVersion(null)
    },
    onSettled: refreshQuotations,
  })

  const quotation = query.data?.quotation
  const busy = mutation.isPending || withdrawal.isPending

  function submit(event) {
    event.preventDefault()
    if (busy) return
    const form = new FormData(event.currentTarget)
    withdrawal.reset()

    mutation.mutate({
      price_bdt: Number(form.get('price_bdt')),
      quantity: Number(form.get('quantity')),
      lead_time_days: Number(form.get('lead_time_days')),
      valid_until: new Date(form.get('valid_until')).toISOString(),
      conditions: form.get('conditions'),
      expected_version: quotation?.version || 0,
    })
  }

  function confirmWithdrawal() {
    if (busy || confirmingVersion !== quotation?.version) return
    mutation.reset()
    withdrawal.mutate(confirmingVersion)
  }

  return (
    <section className="mt-5 space-y-3 border-t border-line pt-4" aria-label="Workshop quotation">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="font-semibold text-navy">Your quotation</h3>
        {quotation && (
          <Link className="text-link" to={`/rfqs/${invitation.rfq.id}`}>
            View award outcome
          </Link>
        )}
      </div>

      <RequestError error={query.error || mutation.error || withdrawal.error} />

      {query.isPending && <p role="status">Loading quotation...</p>}

      {quotation && (
        <div className="rounded-lg bg-cloud p-3">
          <p className="text-sm text-muted">
            Version {quotation.version} | {currency.format(quotation.price_bdt)} |
            {' '}{quotation.quantity} units | {quotation.lead_time_days} days |
            {' '}Valid until {displayDateTime(quotation.valid_until)}
          </p>
          {quotation.withdrawn && (
            <p className="mt-1 text-sm font-semibold text-warning">
              Quotation withdrawn
            </p>
          )}
        </div>
      )}

      {query.data && !query.data.can_submit && (
        <p className="text-sm text-muted">
          The quotation window is closed for this invitation.
        </p>
      )}

      {query.data?.can_submit && (
        <form key={quotation?.id || 'new'} onSubmit={submit} className="space-y-3">
          <fieldset disabled={busy} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            {inputs.map(([name, label]) => (
              <label key={name} className="text-sm font-medium">
                {label}
                <input
                  className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
                  name={name}
                  type="number"
                  min="1"
                  step="1"
                  required
                  max={name === 'price_bdt' ? Number.MAX_SAFE_INTEGER : 2147483647}
                  defaultValue={quotation?.[name] ?? (name === 'quantity' ? invitation.rfq.quantity : undefined)}
                />
              </label>
            ))}

            <label className="text-sm font-medium">
              Offer valid until
              <input
                className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
                name="valid_until"
                type="datetime-local"
                required
                defaultValue={localDateTime(quotation?.valid_until)}
              />
            </label>

            <label className="text-sm font-medium sm:col-span-2 lg:col-span-4">
              Conditions
              <textarea
                className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
                name="conditions"
                rows={2}
                maxLength={2000}
                defaultValue={quotation?.conditions}
              />
            </label>
          </fieldset>

          <button className="btn btn-primary disabled:opacity-50" type="submit" disabled={busy}>
            {mutation.isPending ? 'Submitting...' : quotation?.withdrawn
              ? 'Submit new quotation' : quotation
                ? 'Submit revised quotation' : 'Submit quotation'}
          </button>
        </form>
      )}

      {query.data?.can_submit && quotation && !quotation.withdrawn && (
        confirmingVersion === quotation.version ? (
          <div className="space-y-3 rounded-xl border border-line bg-cloud p-4">
            <p className="font-semibold text-navy">
              Withdraw quotation version {quotation.version}?
            </p>
            <p className="text-sm text-muted">
              The buyer will no longer be able to award this offer.
              Previous versions will be preserved.
            </p>
            <div className="flex flex-wrap gap-2">
              <button type="button" className="btn btn-primary" disabled={busy}
                onClick={confirmWithdrawal}>
                {withdrawal.isPending ? 'Withdrawing...' : 'Confirm withdrawal'}
              </button>
              <button type="button" className="btn btn-secondary" disabled={busy}
                onClick={() => setConfirmingVersion(null)}>
                Cancel
              </button>
            </div>
          </div>
        ) : (
          <button type="button" className="btn btn-secondary text-warning"
            disabled={busy}
            onClick={() => setConfirmingVersion(quotation.version)}>
            Withdraw quotation
          </button>
        )
      )}

      {mutation.isSuccess && (
        <p className="text-sm text-success" role="status">
          Quotation version {mutation.data.quotation.version} saved.
        </p>
      )}

      {withdrawal.isSuccess && (
        <p className="text-sm text-success" role="status">
          Quotation withdrawn successfully.
        </p>
      )}

      <QuotationHistory query={history} />
    </section>
  )
}
