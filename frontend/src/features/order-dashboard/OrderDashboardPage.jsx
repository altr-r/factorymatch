import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { FileText, Scale, PackageCheck, Clock, Truck } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { getOrderDashboard } from '../../services/api.js'
import { displayDate, displayDateTime } from '../../services/dates.js'

const number = new Intl.NumberFormat('en-BD')

const money = new Intl.NumberFormat('en-BD', {
  style: 'currency',
  currency: 'BDT',
  maximumFractionDigits: 0,
})

const emptyFilters = {
  from: '',
  to: '',
  status: '',
}

function formatStatus(status) {
  return (status || 'unknown').replaceAll('-', ' ')
}

function SummaryCard({ label, value, icon: Icon, warning = false }) {
  return (
    <article className="rounded-2xl border border-line bg-white p-5">
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm font-medium text-muted">{label}</p>
        <Icon
          size={20}
          className={warning ? 'text-warning' : 'text-brand'}
          aria-hidden="true"
        />
      </div>

      <p className={`mt-3 text-3xl font-semibold ${
        warning && value > 0 ? 'text-warning' : 'text-navy'
      }`}>
        {number.format(value)}
      </p>
    </article>
  )
}

function StatusBreakdown({ title, rows, emptyText }) {
  const total = rows.reduce((sum, row) => sum + row.count, 0)

  return (
    <section className="rounded-2xl border border-line bg-white p-5">
      <h2 className="text-lg font-semibold text-navy">{title}</h2>

      {rows.length === 0 ? (
        <p className="mt-4 text-sm text-muted">{emptyText}</p>
      ) : (
        <div className="mt-5 space-y-4">
          {rows.map((row) => (
            <div key={row.status}>
              <div className="mb-2 flex justify-between gap-3 text-sm">
                <span className="capitalize text-muted">
                  {formatStatus(row.status)}
                </span>
                <span className="font-semibold text-navy">
                  {number.format(row.count)}
                </span>
              </div>

              <div className="h-2 overflow-hidden rounded-full bg-cloud">
                <div
                  aria-hidden="true"
                  className={`h-full rounded-full ${
                    row.status === 'overdue'
                      ? 'bg-warning'
                      : ['done', 'delivered'].includes(row.status)
                        ? 'bg-success'
                        : 'bg-brand'
                  }`}
                  style={{
                    width: `${total > 0 ? row.count / total * 100 : 0}%`,
                  }}
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </section>
  )
}

function OrdersTable({ orders, total }) {
  return (
    <section className="overflow-hidden rounded-2xl border border-line bg-white">
      <div className="border-b border-line p-5">
        <h2 className="text-lg font-semibold text-navy">
          Manufacturing orders
        </h2>

        <p className="mt-1 text-sm text-muted">
          Showing {orders.length} of {total} matching orders.
        </p>
      </div>

      {orders.length === 0 ? (
        <p className="p-5 text-sm text-muted">
          No manufacturing orders match the selected filters.
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <caption className="sr-only">
              Filtered manufacturing order records
            </caption>

            <thead className="bg-cloud text-navy">
              <tr>
                <th scope="col" className="p-4">Order</th>
                <th scope="col" className="p-4">RFQ</th>
                <th scope="col" className="p-4">Workshop</th>
                <th scope="col" className="p-4">Price</th>
                <th scope="col" className="p-4">Quantity</th>
                <th scope="col" className="p-4">Status</th>
                <th scope="col" className="p-4">Created</th>
                <th scope="col" className="p-4">Delivery date</th>
              </tr>
            </thead>

            <tbody className="divide-y divide-line">
              {orders.map((order) => (
                <tr key={order.id}>
                  <td className="whitespace-nowrap p-4">
                    <Link
                      className="text-link font-semibold"
                      to={`/orders?order=${order.id}`}
                    >
                      #{order.id}
                    </Link>
                  </td>

                  <td className="min-w-44 p-4">
                    {order.rfq_title || `RFQ #${order.rfq_id}`}
                  </td>

                  <td className="min-w-36 p-4">
                    {order.workshop_name || 'Not recorded'}
                  </td>

                  <td className="whitespace-nowrap p-4">
                    {money.format(order.price_bdt)}
                  </td>

                  <td className="p-4">{order.quantity}</td>

                  <td className="whitespace-nowrap p-4">
                    <span className="rounded-full bg-cloud px-3 py-1 capitalize">
                      {formatStatus(order.status)}
                    </span>
                  </td>

                  <td className="whitespace-nowrap p-4">
                    {displayDateTime(order.created_at)}
                  </td>

                  <td className="whitespace-nowrap p-4">
                    {order.agreed_delivery_date
                      ? displayDate(order.agreed_delivery_date)
                      : 'Not recorded'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

export default function OrderDashboardPage() {
  const { user, token } = useAuth()

  const [draft, setDraft] = useState({ ...emptyFilters })
  const [filters, setFilters] = useState({ ...emptyFilters })

  const query = useQuery({
    queryKey: ['order-dashboard', user.id, user.role, filters],
    queryFn: ({ signal }) =>
      getOrderDashboard(filters, { accessToken: token, signal }),
    retry: false,
    refetchInterval: 30_000,
  })

  const report = query.data

  const statusOptions = [
    ...new Set([
      ...(report?.available_statuses || []),
      draft.status,
      filters.status,
    ].filter(Boolean)),
  ]

  const invalidRange =
    draft.from && draft.to && draft.from > draft.to

  function updateFilter(name, value) {
    setDraft((previous) => ({
      ...previous,
      [name]: value,
    }))
  }

  function applyFilters(event) {
    event.preventDefault()

    if (!invalidRange) {
      setFilters({ ...draft })
    }
  }

  function resetFilters() {
    setDraft({ ...emptyFilters })
    setFilters({ ...emptyFilters })
  }

  return (
    <WorkspaceContent
      title="Order dashboard"
      description="Monitor your sourcing activity, manufacturing orders, production progress and completed deliveries."
    >
      <form
        onSubmit={applyFilters}
        className="space-y-4 rounded-2xl border border-line bg-white p-5"
      >
        <h2 className="font-semibold text-navy">Report filters</h2>

        <div className="grid gap-4 sm:grid-cols-3">
          <label className="text-sm font-medium">
            From date
            <input
              type="date"
              className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
              value={draft.from}
              max={draft.to || undefined}
              onChange={(event) => updateFilter('from', event.target.value)}
            />
          </label>

          <label className="text-sm font-medium">
            To date
            <input
              type="date"
              className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
              value={draft.to}
              min={draft.from || undefined}
              onChange={(event) => updateFilter('to', event.target.value)}
            />
          </label>

          <label className="text-sm font-medium">
            Order status
            <select
              className="mt-1 block w-full rounded-lg border border-line px-3 py-2"
              value={draft.status}
              onChange={(event) => updateFilter('status', event.target.value)}
            >
              <option value="">All statuses</option>

              {statusOptions.map((status) => (
                <option key={status} value={status}>
                  {formatStatus(status)}
                </option>
              ))}
            </select>
          </label>
        </div>

        {invalidRange && (
          <p role="alert" className="text-sm text-warning">
            The start date must not be after the end date.
          </p>
        )}

        <p className="text-sm text-muted">
          Dates use Bangladesh calendar time and filter record creation dates.
          Order status filters apply to orders and their related milestones
          and deliveries.
        </p>

        <div className="flex flex-wrap gap-2">
          <button
            type="submit"
            className="btn btn-primary disabled:opacity-50"
            disabled={Boolean(invalidRange)}
          >
            Apply filters
          </button>

          <button
            type="button"
            className="btn btn-secondary"
            onClick={resetFilters}
          >
            Reset filters
          </button>
        </div>
      </form>

      <RequestError error={query.error} />

      {query.isPending && (
        <p role="status" className="text-sm text-muted">
          Loading dashboard...
        </p>
      )}

      {report && !query.error && (
        <>
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
            <SummaryCard
              label={user.role === 'buyer' ? 'RFQs created' : 'RFQs received'}
              value={report.rfq_count}
              icon={FileText}
            />

            <SummaryCard
              label={user.role === 'buyer'
                ? 'Quotations received'
                : 'Quotations submitted'}
              value={report.quotation_count}
              icon={Scale}
            />

            <SummaryCard
              label="Awarded orders"
              value={report.awarded_orders}
              icon={PackageCheck}
            />

            <SummaryCard
              label="Overdue milestones"
              value={report.overdue_milestones}
              icon={Clock}
              warning
            />

            <SummaryCard
              label="Completed deliveries"
              value={report.completed_deliveries}
              icon={Truck}
            />
          </div>

          <div className="grid gap-4 lg:grid-cols-2">
            <StatusBreakdown
              title="Order status breakdown"
              rows={report.order_statuses || []}
              emptyText="No matching order status records."
            />

            <StatusBreakdown
              title="Production milestone statuses"
              rows={report.milestone_statuses || []}
              emptyText="No matching production milestones have been recorded."
            />
          </div>

          <OrdersTable
            orders={report.orders || []}
            total={report.awarded_orders}
          />

          <p className="text-xs text-muted">
            Report generated at {displayDateTime(report.generated_at)}.
          </p>
        </>
      )}
    </WorkspaceContent>
  )
}
