import { useId, useState } from 'react'
import DrawingsPanel from './DrawingsPanel.jsx'

// Read-only drawings for an invited supplier, loaded only when opened so
// the invitations page does not fetch drawings for every card. Callers
// must not render this for a declined invitation: access ends there.
export default function InvitationDrawings({ rfqId, userId }) {
  const [expanded, setExpanded] = useState(false)
  const panelId = useId()

  return (
    <div className="mt-5 border-t border-line pt-4">
      <button
        className="btn btn-secondary transition-transform duration-150 ease-out active:scale-[0.97] motion-reduce:transition-none"
        type="button"
        aria-expanded={expanded}
        aria-controls={panelId}
        onClick={() => setExpanded((current) => !current)}
      >
        {expanded ? 'Hide technical drawings' : 'View technical drawings'}
      </button>
      {expanded && (
        <div id={panelId}>
          <DrawingsPanel rfqId={rfqId} canUpload={false} userId={userId} embedded />
        </div>
      )}
    </div>
  )
}
