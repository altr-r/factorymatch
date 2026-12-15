import { Link } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { WorkshopCard } from '../workshops/WorkshopCard.jsx'
import { useShortlist } from './useShortlist.js'

export function ShortlistPage() {
  const shortlist = useShortlist()
  return (
    <WorkspaceContent title="Workshop shortlist" description="Invite saved workshops from any open RFQ."
      actions={<Link className="btn btn-primary" to="/search">Find workshops</Link>}>
      <RequestError error={shortlist.list.error || shortlist.change.error} />
      {shortlist.list.isPending && <p role="status">Loading shortlist…</p>}
      {shortlist.list.data?.length === 0 && <p className="rounded-xl border border-dashed border-line bg-white p-5">Your shortlist is empty. Save a workshop from search to get started.</p>}
      <div className="grid gap-4 md:grid-cols-2">
        {shortlist.list.data?.map((workshop) => <WorkshopCard key={workshop.id} workshop={workshop} shortlist={shortlist} />)}
      </div>
    </WorkspaceContent>
  )
}
