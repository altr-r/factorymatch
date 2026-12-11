import { ArrowRight, CircleDashed, CircleCheck, Hammer } from 'lucide-react'
import { Link } from 'react-router'
import { statusCopy } from '../routes/registry.js'

const statusStyles = {
  ready: 'border-emerald-200 bg-emerald-50 text-emerald-800',
  partial: 'border-amber-200 bg-amber-50 text-amber-800',
  planned: 'border-slate-300 bg-slate-100 text-slate-700',
}

const statusIcons = {
  ready: CircleCheck,
  partial: Hammer,
  planned: CircleDashed,
}

export function StatusPill({ status }) {
  const Icon = statusIcons[status]
  return (
    <span className={`inline-flex min-h-8 items-center gap-1.5 rounded-full border px-3 text-[13px] font-semibold ${statusStyles[status]}`}>
      <Icon className="h-4 w-4" aria-hidden="true" />
      {statusCopy[status]}
    </span>
  )
}

export default function PageShell({ route }) {
  const Icon = route.icon
  const roleText = route.roles.length ? route.roles.join(' / ') : 'public'

  return (
    <section aria-labelledby="page-title" className="mx-auto w-full max-w-5xl">
      <div className="flex flex-wrap items-center gap-3 text-sm font-semibold text-muted">
        <span>{route.group}</span>
        <span aria-hidden="true">/</span>
        <span>{route.feature}</span>
        <StatusPill status={route.status} />
      </div>

      <div className="mt-6 grid gap-8 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <div>
          <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-navy text-white">
            <Icon className="h-6 w-6" aria-hidden="true" />
          </div>
          <h1 id="page-title" className="mt-5 text-4xl font-semibold tracking-[-0.03em] text-navy sm:text-5xl">
            {route.label}
          </h1>
          <p className="mt-4 max-w-2xl text-lg leading-8 text-muted">{route.description}</p>
          <Link to="/search" className="text-link mt-4">
            Search workshops
            <ArrowRight className="h-4 w-4" aria-hidden="true" />
          </Link>
        </div>

        <aside className="rounded-2xl border border-line bg-white p-5">
          <h2 className="text-base font-semibold text-navy">Next implementation step</h2>
          <p className="mt-2 text-[15px] leading-6 text-muted">{route.nextStep}</p>
          <dl className="mt-5 space-y-3 border-t border-line pt-4 text-sm">
            <div className="flex items-start justify-between gap-4">
              <dt className="font-medium text-muted">Access</dt>
              <dd className="text-right font-semibold capitalize text-ink">{roleText}</dd>
            </div>
            <div className="flex items-start justify-between gap-4">
              <dt className="font-medium text-muted">Owner</dt>
              <dd className="text-right font-semibold text-ink">{route.owner}</dd>
            </div>
          </dl>
        </aside>
      </div>

      <div className="mt-10 rounded-2xl border border-line bg-white p-6">
        <h2 className="text-xl font-semibold text-navy">Implementation checklist</h2>
        <ol className="mt-5 grid gap-4 md:grid-cols-3">
          {[
            ['Connect the API', 'Add the endpoint function in services/api.js and call it through TanStack Query.'],
            ['Handle every state', 'Build loading, empty, error, and success states before adding extra controls.'],
            ['Verify access', 'Check the route role in the interface and keep backend authorization as the boundary.'],
          ].map(([title, body], index) => (
            <li key={title} className="rounded-xl bg-cloud p-4">
              <span className="flex h-8 w-8 items-center justify-center rounded-full bg-navy text-sm font-bold text-white">{index + 1}</span>
              <h3 className="mt-4 font-semibold text-navy">{title}</h3>
              <p className="mt-1.5 text-sm leading-6 text-muted">{body}</p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  )
}
