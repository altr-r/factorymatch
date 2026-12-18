import { RequestError } from '../../components/WorkspaceContent.jsx'
import { displayDateTime } from '../../services/dates.js'

const currency = new Intl.NumberFormat('en-BD', {
  style: 'currency',
  currency: 'BDT',
  maximumFractionDigits: 0,
})

// FAC-40: Shared history table for buyers and manufacturers.
export default function QuotationHistory({ query, workshopNames }) {
  const quotations = query.data?.quotations || []
  const latestByWorkshop = new Map()

  for (const quote of quotations) {
    const current = latestByWorkshop.get(quote.workshop_id)

    if (!current || quote.version > current.version) {
      latestByWorkshop.set(quote.workshop_id, quote)
    }
  }

  return (
    <details className="mt-4 rounded-xl border border-line bg-white">
      <summary className="cursor-pointer p-4 font-semibold text-navy">
        Quotation revision history
        {query.isSuccess && ` (${quotations.length} records)`}
      </summary>

      <div className="space-y-3 border-t border-line p-4">
        <RequestError error={query.error} />

        {query.isPending && (
          <p role="status" className="text-sm text-muted">
            Loading quotation history…
          </p>
        )}

        {query.isSuccess && quotations.length === 0 && (
          <p className="text-sm text-muted">
            No quotation history available.
          </p>
        )}

        {quotations.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-cloud text-navy">
                <tr>
                  {workshopNames && <th className="p-3">Workshop</th>}
                  <th className="p-3">Version</th>
                  <th className="p-3">Price</th>
                  <th className="p-3">Quantity</th>
                  <th className="p-3">Lead time</th>
                  <th className="p-3">Recorded at</th>
                  <th className="p-3">Conditions</th>
                  <th className="p-3">Status</th>
                </tr>
              </thead>

              <tbody className="divide-y divide-line">
                {quotations.map((quote) => {
                  const isLatest =
                    latestByWorkshop.get(quote.workshop_id)?.id === quote.id

                  const status = quote.withdrawn
                    ? isLatest ? 'Withdrawn (latest)' : 'Withdrawal recorded'
                    : isLatest ? 'Latest offer' : 'Previous offer'

                  return (
                    <tr key={quote.id}>
                      {workshopNames && (
                        <td className="p-3">
                          {workshopNames.get(quote.workshop_id)
                            || `Workshop #${quote.workshop_id}`}
                        </td>
                      )}

                      <td className="p-3">{quote.version}</td>
                      <td className="p-3">
                        {currency.format(quote.price_bdt)}
                      </td>
                      <td className="p-3">{quote.quantity}</td>
                      <td className="p-3">{quote.lead_time_days} days</td>
                      <td className="p-3">{displayDateTime(quote.created_at)}</td>
                      <td className="max-w-xs break-words p-3">
                        {quote.conditions || 'None'}
                      </td>
                      <td className="p-3">
                        <span className={
                          quote.withdrawn
                            ? 'font-medium text-warning'
                            : isLatest
                              ? 'font-medium text-brand'
                              : 'text-muted'
                        }>
                          {status}
                        </span>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </details>
  )
}