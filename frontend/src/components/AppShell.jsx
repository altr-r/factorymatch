import { useState } from 'react'
import { Factory, Menu, X } from 'lucide-react'
import { Link, NavLink, Outlet } from 'react-router'
import { navGroups, navRoutes } from '../routes/registry.js'

function Navigation({ onNavigate }) {
  return (
    <nav aria-label="FactoryMatch" className="space-y-6">
      {navGroups.map((group) => (
        <div key={group}>
          <p className="px-3 text-[13px] font-semibold text-white/55">{group}</p>
          <div className="mt-2 space-y-1">
            {navRoutes
              .filter((route) => route.group === group)
              .map((route) => {
                const Icon = route.icon
                return (
                  <NavLink
                    key={route.id}
                    to={route.path}
                    onClick={onNavigate}
                    className={({ isActive }) =>
                      `nav-link flex min-h-11 items-center gap-3 rounded-lg px-3 text-sm font-medium ${
                        isActive ? 'bg-white text-navy' : 'text-white/75 hover:bg-white/10 hover:text-white'
                      }`
                    }
                  >
                    <Icon className="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
                    <span>{route.label}</span>
                  </NavLink>
                )
              })}
          </div>
        </div>
      ))}
    </nav>
  )
}

export default function AppShell() {
  const [menuOpen, setMenuOpen] = useState(false)

  return (
    <div className="min-h-svh bg-cloud lg:grid lg:grid-cols-[272px_minmax(0,1fr)]">
      <a className="skip-link" href="#main-content">Skip to content</a>

      <aside className="sticky top-0 hidden h-svh overflow-y-auto bg-navy-deep px-4 py-5 lg:block">
        <Link to="/" className="nav-link flex min-h-11 items-center gap-3 rounded-lg px-3 font-bold text-white">
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-brand">
            <Factory className="h-5 w-5" aria-hidden="true" />
          </span>
          FactoryMatch
        </Link>
        <div className="mt-8">
          <Navigation />
        </div>
      </aside>

      <div className="min-w-0">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-line bg-white/95 px-4 backdrop-blur sm:px-6 lg:px-10">
          <div className="flex items-center gap-3">
            <button
              type="button"
              className="nav-link flex h-11 w-11 items-center justify-center rounded-lg border border-line bg-white text-navy lg:hidden"
              aria-label={menuOpen ? 'Close navigation' : 'Open navigation'}
              aria-expanded={menuOpen}
              onClick={() => setMenuOpen((open) => !open)}
            >
              {menuOpen ? <X className="h-5 w-5" aria-hidden="true" /> : <Menu className="h-5 w-5" aria-hidden="true" />}
            </button>
            <Link to="/" className="flex min-h-11 items-center gap-2 font-bold text-navy lg:hidden">
              <Factory className="h-5 w-5 text-brand" aria-hidden="true" />
              FactoryMatch
            </Link>
            <p className="hidden text-sm font-medium text-muted lg:block">Manufacturing sourcing workspace</p>
          </div>
          <div className="flex items-center gap-2">
            <Link to="/login" className="btn btn-secondary hidden sm:inline-flex">Sign in</Link>
            <Link to="/register" className="btn btn-primary">Create account</Link>
          </div>
        </header>

        {menuOpen && (
          <div className="fixed inset-0 z-40 lg:hidden">
            <button
              type="button"
              aria-label="Close navigation"
              className="absolute inset-0 bg-navy-deep/45"
              onClick={() => setMenuOpen(false)}
            />
            <aside className="drawer absolute inset-y-0 left-0 w-[min(320px,88vw)] overflow-y-auto bg-navy-deep px-4 py-5 shadow-2xl">
              <div className="mb-7 flex items-center justify-between">
                <span className="flex items-center gap-2 font-bold text-white">
                  <Factory className="h-5 w-5" aria-hidden="true" />
                  FactoryMatch
                </span>
                <button
                  type="button"
                  className="nav-link flex h-11 w-11 items-center justify-center rounded-lg text-white hover:bg-white/10"
                  aria-label="Close navigation"
                  onClick={() => setMenuOpen(false)}
                >
                  <X className="h-5 w-5" aria-hidden="true" />
                </button>
              </div>
              <Navigation onNavigate={() => setMenuOpen(false)} />
            </aside>
          </div>
        )}

        <main id="main-content" className="px-4 py-8 sm:px-6 lg:px-10 lg:py-12">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
