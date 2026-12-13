import { Link, useParams } from 'react-router'
import { WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import SupplierAwardPanel from './SupplierAwardPanel.jsx'

export default function SupplierComparisonPage() {
  const { id } = useParams()
  const { user, token } = useAuth()
  return (
    <WorkspaceContent title="Compare quotations" description="Review the latest offers and select a supplier."
      actions={<Link className="btn btn-secondary" to={`/rfqs/${id}`}>Back to RFQ</Link>}>
      <SupplierAwardPanel key={`${user.id}:${id}`} rfqId={id} user={user} accessToken={token} />
    </WorkspaceContent>
  )
}
