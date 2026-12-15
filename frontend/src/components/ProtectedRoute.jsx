import { Link, Navigate, useLocation } from 'react-router'
import { LoaderCircle, ShieldAlert } from 'lucide-react'
import { useAuth } from '../context/useAuth.js'
import { roleHomePath } from '../routes/registry.js'

export default function ProtectedRoute({ roles = [], children }) {
  const { user, loading } = useAuth()
  const location = useLocation()

  if (loading) {
    return (
      <div className="flex min-h-64 items-center justify-center" role="status" aria-live="polite">
        <LoaderCircle className="h-6 w-6 animate-spin text-brand motion-reduce:animate-none" aria-hidden="true" />
        <span className="ml-3 font-medium text-muted">Restoring your session</span>
      </div>
    )
  }

  if (!user) {
    return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}` }} />
  }

  if (roles.length && !roles.includes(user.role)) {
    return (
      <section className="mx-auto max-w-xl rounded-2xl border border-line bg-white p-6" aria-labelledby="access-title">
        <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-cloud text-brand"><ShieldAlert aria-hidden="true" /></span>
        <h1 id="access-title" className="mt-5 text-2xl font-semibold text-navy">This workspace is for {roles.join(' or ')} accounts</h1>
        <p className="mt-2 leading-7 text-muted">You are signed in as a {user.role}. Use your own workspace, or sign out and sign in with the required account type.</p>
        <Link to={roleHomePath(user.role)} className="btn btn-primary mt-5">Open {user.role} workspace</Link>
      </section>
    )
  }

  return children
}
