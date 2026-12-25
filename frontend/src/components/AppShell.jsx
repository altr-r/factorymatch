import { useState } from 'react'
import { Factory, Menu, X } from 'lucide-react'
import { Link, Outlet, useLocation, useNavigate } from 'react-router'
import { activeNavId, navGroups, navRoutes, roleHomePath } from '../routes/registry.js'
import { useAuth } from '../context/useAuth.js'

function Navigation({ onNavigate, user }) {
  const { pathname } = useLocation()
  const activeId = activeNavId(pathname, user?.role)
  const visibleRoutes = navRoutes.filter((route) => route.roles.length === 0 || route.roles.includes(user?.role))
  return (
    <nav aria-label="FactoryMatch" className="space-y-6">
      {navGroups.map((group) => {
        const groupRoutes = visibleRoutes.filter((route) => route.group === group)
        if (!groupRoutes.length) return null
        return (
        <div key={group}>
          <p className="px-3 text-[13px] font-semibold text-white/55">{group}</p>
          <div className="mt-2 space-y-1">
            {groupRoutes
              .map((route) => {
                const Icon = route.icon
                return (
                  <Link
                    key={route.id}
                    to={route.path}
                    onClick={onNavigate}
                    aria-current={route.id === activeId ? 'page' : undefined}
                    className={`nav-link flex min-h-11 items-center gap-3 rounded-lg px-3 text-sm font-medium ${
                      route.id === activeId ? 'bg-white text-navy' : 'text-white/75 hover:bg-white/10 hover:text-white'
                    }`}
                  >
                    <Icon className="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
                    <span>{route.label}</span>
                  </Link>
                )
              })}
          </div>
        </div>
        )
      })}
    </nav>
  )
}

export default function AppShell() {
  const [menuOpen, setMenuOpen] = useState(false)
  const [signingOut, setSigningOut] = useState(false)
  const { user, loading, logout } = useAuth()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const onAccount = pathname === '/account'
  const homePath = user ? roleHomePath(user.role) : '/'

  async function handleSignOut() {
    setSigningOut(true)
    await logout()
    setMenuOpen(false)
    navigate('/login', { replace: true })
  }

  return (
    <div className="min-h-svh bg-cloud lg:grid lg:grid-cols-[272px_minmax(0,1fr)]">
      <a className="skip-link" href="#main-content">Skip to content</a>

      <aside className="sticky top-0 hidden h-svh overflow-y-auto bg-navy-deep px-4 py-5 lg:block">
        <Link to={homePath} className="nav-link flex min-h-11 items-center gap-3 rounded-lg px-3 font-bold text-white">
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-brand">
            <Factory className="h-5 w-5" aria-hidden="true" />
          </span>
          FactoryMatch
        </Link>
        <div className="mt-8">
          <Navigation user={user} />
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
            <Link to={homePath} className="flex min-h-11 items-center gap-2 font-bold text-navy lg:hidden">
              <Factory className="h-5 w-5 text-brand" aria-hidden="true" />
              FactoryMatch
            </Link>
            <p className="hidden text-sm font-medium text-muted lg:block">Manufacturing sourcing workspace</p>
          </div>
          <div className="flex items-center gap-2">
            {loading ? (
              <span className="text-sm font-medium text-muted" role="status">Restoring session</span>
            ) : user ? (
              <>
                <Link
                  to="/account"
                  aria-current={onAccount ? 'page' : undefined}
                  className={`nav-link hidden min-h-11 items-center rounded-lg px-3 text-right sm:flex sm:flex-col sm:justify-center ${onAccount ? 'bg-cloud' : ''}`}
                  aria-label={`Account status for ${user.name}`}
                >
                  <span className="max-w-44 truncate text-sm font-semibold leading-5 text-navy">{user.name}</span>
                  <span className="text-xs font-medium capitalize leading-4 text-muted">
                    {user.role} · {user.status}
                  </span>
                </Link>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={handleSignOut}
                  disabled={signingOut}
                >
                  {signingOut ? 'Signing out' : 'Sign out'}
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="btn btn-secondary hidden sm:inline-flex">Sign in</Link>
                <Link to="/register" className="btn btn-primary">Create account</Link>
              </>
            )}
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
                <Link
                  to={homePath}
                  onClick={() => setMenuOpen(false)}
                  className="nav-link flex min-h-11 items-center gap-2 rounded-lg px-2 font-bold text-white"
                >
                  <Factory className="h-5 w-5" aria-hidden="true" />
                  FactoryMatch
                </Link>
                <button
                  type="button"
                  className="nav-link flex h-11 w-11 items-center justify-center rounded-lg text-white hover:bg-white/10"
                  aria-label="Close navigation"
                  onClick={() => setMenuOpen(false)}
                >
                  <X className="h-5 w-5" aria-hidden="true" />
                </button>
              </div>
              <Navigation user={user} onNavigate={() => setMenuOpen(false)} />
              {user && (
                <Link
                  to="/account"
                  onClick={() => setMenuOpen(false)}
                  aria-current={onAccount ? 'page' : undefined}
                  className={`nav-link mt-6 flex min-h-11 items-center rounded-lg px-3 text-sm font-medium ${onAccount ? 'bg-white text-navy' : 'text-white/75 hover:bg-white/10 hover:text-white'}`}
                >
                  Account status
                </Link>
              )}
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
