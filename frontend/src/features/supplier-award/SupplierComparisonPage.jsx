import { Link, useParams } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import SupplierAwardPanel from './SupplierAwardPanel.jsx'

export default function SupplierComparisonPage() {
  const { id } = useParams()
  const { user, token, loading } = useAuth()
  return <div className="mx-auto w-full max-w-6xl"><Link className="text-link" to={`/rfqs/${id}`}>Back to RFQ</Link>{loading ? <p className="mt-6 text-muted">Loading session…</p> : user?.role === 'buyer' ? <SupplierAwardPanel key={`${user.id}:${id}`} rfqId={id} user={user} accessToken={token} /> : <p className="mt-6 text-muted">Sign in as a buyer to compare and award quotations. Shared authentication must be connected.</p>}</div>
}
