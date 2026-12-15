import { ArrowRight } from 'lucide-react'
import { Link } from 'react-router'

export default function PageShell({ route }) {
  const Icon = route.icon

  return (
    <section aria-labelledby="page-title" className="mx-auto w-full max-w-3xl">
      <p className="text-sm font-semibold text-muted">{route.group}</p>
      <div className="mt-6 rounded-2xl border border-line bg-white p-6 sm:p-8">
        <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-navy text-white">
          <Icon className="h-6 w-6" aria-hidden="true" />
        </div>
        <h1 id="page-title" className="mt-5 text-4xl font-semibold tracking-[-0.03em] text-navy">
          {route.label}
        </h1>
        <p className="mt-4 max-w-2xl text-lg leading-8 text-muted">{route.description}</p>
        <p className="mt-6 rounded-xl bg-cloud p-4 text-sm leading-6 text-muted">
          This workspace is not available yet. You can continue with verified workshop discovery.
        </p>
        <Link to="/search" className="text-link mt-4">
          Search workshops
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </div>
    </section>
  )
}
