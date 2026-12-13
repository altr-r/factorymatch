import { LoaderCircle } from 'lucide-react'
import { Navigate, useLocation } from 'react-router'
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
    return (
      <Navigate
        to="/login"
        replace
        state={{ from: `${location.pathname}${location.search}` }}
      />
    )
  }

  if (roles.length && !roles.includes(user.role)) {
    return <Navigate to={roleHomePath(user.role)} replace />
  }

  return children
}
