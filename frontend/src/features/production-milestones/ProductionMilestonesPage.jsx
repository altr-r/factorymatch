import { Link, useSearchParams } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import ProductionMilestonesPanel from './ProductionMilestonesPanel.jsx'

export default function ProductionMilestonesPage() {
  const { user, token, loading } = useAuth()
  const [searchParams] = useSearchParams()
  const order = searchParams.get('order') || ''
  if (loading) return <p role="status">Loading account…</p>
  if (!user || !token) return <section className="mx-auto max-w-5xl rounded-2xl border border-line bg-white p-6"><h1 className="text-2xl font-semibold text-navy">Production milestones</h1><p className="mt-2 text-muted">Sign in as the buyer or assigned manufacturer to view your orders.</p><Link className="text-link mt-2" to="/login">Sign in</Link></section>
  if (!['buyer', 'manufacturer'].includes(user.role)) return <p role="alert">This page is available to buyers and manufacturers only.</p>
  return <ProductionMilestonesPanel key={`${user.id}:${user.role}:${order}`} user={user} accessToken={token} initialOrder={order} />
}
