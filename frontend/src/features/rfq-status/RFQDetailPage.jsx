import { Link, useParams } from 'react-router'
import PageShell from '../../components/PageShell.jsx'
import { useAuth } from '../../context/useAuth.js'
import SupplierAwardPanel from '../supplier-award/SupplierAwardPanel.jsx'
import RFQStatusPanel from './RFQStatusPanel.jsx'

export default function RFQDetailPage({ route }) {
  const { id } = useParams()
  const { user, token, loading } = useAuth()
  return (
    <>
      <PageShell route={route} />
      <div className="mx-auto w-full max-w-5xl">
        {!loading && user?.role === 'buyer' && <RFQStatusPanel key={`${user.id}:${id}`} rfqId={id} buyerId={user.id} accessToken={token} />}
        {!loading && user?.role === 'buyer' && <Link className="text-link mt-6" to={`/rfqs/${id}/quotations/compare`}>Compare quotations and select supplier</Link>}
        {!loading && user?.role === 'manufacturer' && <SupplierAwardPanel key={`${user.id}:${id}`} rfqId={id} user={user} accessToken={token} />}
        {!loading && !user && <p className="mt-6 rounded-xl border border-line bg-white p-4 text-muted">Sign in as a buyer to manage RFQ status. The shared sign-in flow must be connected before using these controls in the app.</p>}
      </div>
    </>
  )
}
