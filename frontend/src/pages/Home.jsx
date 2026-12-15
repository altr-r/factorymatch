import {
  ArrowRight,
  BadgeCheck,
  ClipboardList,
  Factory,
  FileText,
  MapPin,
  Scale,
  Search,
  ShieldCheck,
  Wrench,
} from 'lucide-react'
import { Link } from 'react-router'
import { roleHomePath } from '../routes/registry.js'
import { useAuth } from '../context/useAuth.js'

const workflow = [
  {
    icon: Search,
    title: 'Search verified workshops',
    body: 'Filter by process, material, district, and keyword before you shortlist a supplier.',
  },
  {
    icon: FileText,
    title: 'Send one RFQ',
    body: 'Put the part, quantity, tolerances, drawings, and deadline in one request.',
  },
  {
    icon: Scale,
    title: 'Compare quotations',
    body: 'Read price, quantity, lead time, validity, and conditions side by side.',
  },
]

const roles = [
  {
    icon: ClipboardList,
    title: 'Buyers',
    body: 'Maintain an organization profile, shortlist workshops, and review RFQ and order history.',
    role: 'buyer',
    to: '/rfqs',
    action: 'Open buyer workspace',
  },
  {
    icon: Wrench,
    title: 'Manufacturers',
    body: 'Publish a workshop profile, add previous-work photos, and prepare capability records.',
    role: 'manufacturer',
    to: '/my-workshop',
    action: 'Open manufacturer workspace',
  },
  {
    icon: ShieldCheck,
    title: 'Admins',
    body: 'Review workshop verification and suspend or reactivate accounts when access changes.',
    role: 'admin',
    to: '/admin',
    action: 'Open admin workspace',
  },
]

function ProductPreview() {
  return (
    <div className="product-enter overflow-hidden rounded-2xl border border-line bg-white shadow-[0_24px_70px_rgb(20_45_78/0.14)]" role="img" aria-label="FactoryMatch workshop search and RFQ pipeline interface">
      <div className="flex h-12 items-center justify-between border-b border-line px-4 sm:px-5">
        <span className="flex items-center gap-2 text-sm font-bold text-navy">
          <Factory className="h-4 w-4 text-brand" aria-hidden="true" />
          FactoryMatch
        </span>
        <span className="rounded-full bg-cloud px-3 py-1 text-[13px] font-semibold text-muted">Workshop search</span>
      </div>

      <div className="grid md:grid-cols-[0.92fr_1.08fr]">
        <div className="border-b border-line p-4 sm:p-5 md:border-b-0 md:border-r">
          <div className="flex items-center gap-2 rounded-lg border border-line bg-cloud px-3 py-2.5 text-sm text-muted">
            <Search className="h-4 w-4 shrink-0" aria-hidden="true" />
            Process, material, or keyword
          </div>
          <div className="mt-3 grid grid-cols-3 gap-2 text-[13px] font-semibold text-navy">
            <span className="rounded-md bg-cloud px-2.5 py-2">Process</span>
            <span className="rounded-md bg-cloud px-2.5 py-2">Material</span>
            <span className="rounded-md bg-cloud px-2.5 py-2">District</span>
          </div>

          <div className="mt-5 space-y-3">
            {['Verified workshop profile'].map((label, index) => (
              <div key={index} className="rounded-xl border border-line p-4">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <p className="font-semibold text-navy">{label}</p>
                    <p className="mt-1 flex items-center gap-1.5 text-sm text-muted">
                      <MapPin className="h-4 w-4" aria-hidden="true" />
                      District and operating locations
                    </p>
                  </div>
                  <span className="inline-flex shrink-0 items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-[13px] font-semibold text-emerald-800">
                    <BadgeCheck className="h-3.5 w-3.5" aria-hidden="true" />
                    Verified
                  </span>
                </div>
                <div className="mt-4 flex flex-wrap gap-2 text-[13px] font-medium text-muted">
                  <span className="rounded-md bg-cloud px-2.5 py-1.5">Capabilities</span>
                  <span className="rounded-md bg-cloud px-2.5 py-1.5">Previous work</span>
                  <span className="rounded-md bg-cloud px-2.5 py-1.5">Shortlist</span>
                </div>
              </div>
            ))}
            <div className="flex min-h-14 items-center justify-between gap-3 rounded-xl border border-dashed border-line px-4 text-sm">
              <span className="font-semibold text-navy">Shortlist recipients</span>
              <span className="text-muted">Buyer only</span>
            </div>
          </div>
        </div>

        <div className="bg-navy p-4 text-white sm:p-5">
          <p className="text-sm font-semibold text-white/65">RFQ pipeline</p>
          <h2 className="mt-1 text-xl font-semibold tracking-[-0.02em]">From request to production record</h2>

          <div className="relative mt-7">
            <div className="absolute left-0 right-0 top-[18px] h-1 rounded-full bg-white/15" aria-hidden="true" />
            <div className="pipeline-fill absolute left-0 right-0 top-[18px] h-1 rounded-full bg-teal" aria-hidden="true" />
            <ol className="relative grid grid-cols-4 gap-2 text-center text-[13px] font-semibold">
              {['Search', 'RFQ', 'Quote', 'Order'].map((step, index) => (
                <li key={step}>
                  <span className={`mx-auto flex h-10 w-10 items-center justify-center rounded-full border-4 border-navy ${index < 2 ? 'bg-teal text-white' : 'bg-white text-navy'}`}>
                    {index + 1}
                  </span>
                  <span className="mt-2 block">{step}</span>
                </li>
              ))}
            </ol>
          </div>

          <div className="mt-7 space-y-2.5">
            {[
              ['Workshop search', 'Verified suppliers'],
              ['Quotation comparison', 'Price and lead time'],
              ['Production tracking', 'Samples and milestones'],
            ].map(([label, status]) => (
              <div key={label} className="flex min-h-11 items-center justify-between gap-3 rounded-lg bg-white/8 px-3.5 text-sm">
                <span className="font-medium">{label}</span>
                <span className="shrink-0 text-white/65">{status}</span>
              </div>
            ))}
          </div>
          <div className="mt-4 rounded-xl border border-white/15 p-4">
            <p className="text-sm font-semibold">Order record</p>
            <p className="mt-1 text-sm leading-6 text-white/65">Price, quantity, agreed dates, and acceptance stay with the awarded quotation.</p>
          </div>
        </div>
      </div>
    </div>
  )
}

export default function Home() {
  const { user, loading } = useAuth()
  const dashboardPath = user ? roleHomePath(user.role) : '/login'

  return (
    <div className="bg-cloud">
      <a className="skip-link" href="#main-content">Skip to content</a>
      <header className="border-b border-line bg-white">
        <div className="wrap flex h-[72px] items-center justify-between gap-4">
          <Link to={user ? dashboardPath : '/'} className="nav-link flex min-h-11 items-center gap-2.5 rounded-lg font-bold text-navy" aria-label={user ? 'FactoryMatch dashboard' : 'FactoryMatch home'}>
            <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-navy text-white">
              <Factory className="h-5 w-5" aria-hidden="true" />
            </span>
            FactoryMatch
          </Link>
          <nav aria-label="Primary" className="hidden items-center gap-7 text-[15px] font-medium text-muted md:flex">
            <a href="#workflow" className="nav-link flex min-h-11 items-center rounded-md hover:text-navy">Workflow</a>
            <a href="#roles" className="nav-link flex min-h-11 items-center rounded-md hover:text-navy">Roles</a>
            <Link to="/search" className="nav-link flex min-h-11 items-center rounded-md hover:text-navy">Workshops</Link>
          </nav>
          <div className="flex items-center gap-2">
            {loading ? (
              <span className="hidden min-h-11 items-center px-3 text-sm font-medium text-muted sm:inline-flex" role="status">
                Restoring session
              </span>
            ) : user ? (
              <Link to={dashboardPath} className="btn btn-secondary hidden sm:inline-flex">Open dashboard</Link>
            ) : (
              <Link to="/login" className="btn btn-secondary hidden sm:inline-flex">Sign in</Link>
            )}
            <Link to="/search" className="btn btn-primary px-4 sm:px-5">Search workshops</Link>
          </div>
        </div>
      </header>

      <main id="main-content">
        <section className="wrap grid items-center gap-10 py-12 xl:min-h-[calc(100svh-72px)] xl:grid-cols-[0.88fr_1.12fr] xl:gap-14 lg:py-16">
          <div>
            <p className="hero-enter text-sm font-semibold text-teal">Admin-verified workshop profiles</p>
            <h1 className="hero-enter-delay mt-4 max-w-[12ch] text-[44px] font-semibold leading-[1.02] tracking-[-0.04em] text-navy sm:text-6xl lg:text-[68px]">
              Manufacturing sourcing for buyers and workshops in Bangladesh
            </h1>
            <p className="hero-enter-delay-2 mt-6 max-w-xl text-lg leading-8 text-muted">
              FactoryMatch brings workshop search, RFQs, quotations, and production records into one workspace.
            </p>
            <div className="hero-enter-delay-2 mt-8 flex flex-col gap-3 sm:flex-row">
              <Link to="/search" className="btn btn-primary">
                Search workshops
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
              {user ? (
                <Link to={dashboardPath} className="btn btn-secondary">Open dashboard</Link>
              ) : (
                <Link to="/register" className="btn btn-secondary">Create account</Link>
              )}
            </div>
          </div>
          <ProductPreview />
        </section>

        <section id="workflow" className="border-y border-line bg-white">
          <div className="wrap py-16 lg:py-24">
            <div className="grid gap-6 lg:grid-cols-[0.8fr_1.2fr] lg:items-end">
              <h2 className="text-4xl font-semibold tracking-[-0.03em] text-navy sm:text-5xl">The sourcing workflow</h2>
              <p className="max-w-2xl text-lg leading-8 text-muted lg:justify-self-end">
                Move from verified supplier discovery to quotations and production without losing the order record.
              </p>
            </div>
            <div className="mt-10 grid gap-4 md:grid-cols-3">
              {workflow.map((item) => {
                const Icon = item.icon
                return (
                  <article key={item.title} className="rounded-2xl border border-line bg-cloud p-6">
                    <div className="flex items-start justify-between gap-4">
                      <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-white text-brand">
                        <Icon className="h-5 w-5" aria-hidden="true" />
                      </span>
                    </div>
                    <h3 className="mt-6 text-xl font-semibold text-navy">{item.title}</h3>
                    <p className="mt-2 leading-7 text-muted">{item.body}</p>
                  </article>
                )
              })}
            </div>
          </div>
        </section>

        <section id="roles" className="wrap py-16 lg:py-24">
          <h2 className="text-4xl font-semibold tracking-[-0.03em] text-navy sm:text-5xl">Workspaces by role</h2>
          <div className="mt-10 grid gap-4 md:grid-cols-3">
            {roles.map((role) => {
              const Icon = role.icon
              const allowed = !user || user.role === role.role
              const destination = user ? (allowed ? role.to : dashboardPath) : '/register'
              const action = user ? (allowed ? role.action : `Open ${user.role} workspace`) : `Create ${role.role} account`
              return (
                <Link key={role.title} to={destination} className="linked-card group rounded-2xl border border-line bg-white p-6">
                  <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-navy text-white">
                    <Icon className="h-5 w-5" aria-hidden="true" />
                  </span>
                  <h3 className="mt-6 text-xl font-semibold text-navy">{role.title}</h3>
                  <p className="mt-2 leading-7 text-muted">{role.body}</p>
                  <span className="text-link mt-4">
                    {action}
                    <ArrowRight className="h-4 w-4" aria-hidden="true" />
                  </span>
                </Link>
              )
            })}
          </div>
        </section>

        <section className="bg-navy text-white">
          <div className="wrap grid gap-10 py-16 lg:grid-cols-[0.75fr_1.25fr] lg:py-24">
            <div>
              <h2 className="text-4xl font-semibold tracking-[-0.03em] sm:text-5xl">One record from search to production</h2>
              <p className="mt-4 max-w-md text-lg leading-8 text-white/70">
                Keep supplier discovery, quotations, awards, samples, and milestones connected to the same manufacturing order.
              </p>
              <Link to="/search" className="btn btn-light mt-8">
                Search workshops
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </div>
            <ul className="divide-y divide-white/12 border-y border-white/12">
              {[
                ['Verified workshops', 'Review capabilities, operating areas, and previous work.'],
                ['Structured RFQs', 'Invite matched workshops and clarify requirements privately.'],
                ['Comparable quotations', 'Review price, quantity, lead time, validity, and conditions.'],
                ['Production visibility', 'Follow sample approval and milestone progress after award.'],
              ].map(([title, body]) => (
                <li key={title} className="py-5">
                  <h3 className="font-semibold">{title}</h3>
                  <p className="mt-1 text-white/65">{body}</p>
                </li>
              ))}
            </ul>
          </div>
        </section>
      </main>

      <footer className="bg-navy-deep text-white">
        <div className="wrap flex flex-col gap-5 py-10 sm:flex-row sm:items-center sm:justify-between">
          <span className="flex items-center gap-2 font-bold">
            <Factory className="h-5 w-5" aria-hidden="true" />
            FactoryMatch
          </span>
          <p className="text-sm text-white/60">Manufacturing sourcing for buyers and verified workshops.</p>
        </div>
      </footer>
    </div>
  )
}
