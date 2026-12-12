import { useParams } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import RFQStatusPanel from './RFQStatusPanel.jsx'
import RFQInvitationPanel from '../rfq-invitations/RFQInvitationPanel.jsx'
import BuyerClarificationsPanel from '../rfq-clarifications/BuyerClarificationsPanel.jsx'

export default function RFQDetailPage() {
  const { id } = useParams()
  const { user, token, loading } = useAuth()
  return (
    <div className="mx-auto w-full max-w-5xl">
      <header className="mb-6">
        <p className="text-sm font-semibold text-brand-dark">Buyer workspace · Feature 2.3</p>
        <h1 className="mt-2 text-3xl font-semibold text-navy sm:text-4xl">RFQ #{id}</h1>
        <p className="mt-3 max-w-2xl text-muted">Review approved capability matches and track workshop invitations for this request.</p>
      </header>
      <RFQInvitationPanel key={id} rfqId={id} />
      <BuyerClarificationsPanel rfqId={id} />
      {!loading && user?.role === 'buyer' && <RFQStatusPanel key={`${user.id}:${id}`} rfqId={id} buyerId={user.id} accessToken={token} />}
      {!loading && !user && <p className="mt-6 rounded-xl border border-line bg-white p-4 text-muted">RFQ status controls require the shared authentication context. Invitation management checks the authenticated API account.</p>}
    </div>
  )
}
