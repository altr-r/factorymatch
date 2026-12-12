import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { getManufacturerClarificationThread } from '../../services/api.js'
import ClarificationConversation from './ClarificationConversation.jsx'

export default function ManufacturerClarificationsPanel({ invitationId, manufacturerId }) {
  const [expanded, setExpanded] = useState(false)
  const query = useQuery({
    queryKey: ['manufacturer-clarification-thread', manufacturerId, invitationId],
    queryFn: () => getManufacturerClarificationThread(invitationId),
    enabled: expanded,
  })

  return (
    <div className="mt-5 border-t border-line pt-4">
      <button
        className="btn btn-secondary"
        type="button"
        aria-expanded={expanded}
        onClick={() => setExpanded((current) => !current)}
      >
        {expanded ? 'Hide conversation' : 'Ask a question / view conversation'}
      </button>
      {expanded && query.isPending && <p className="mt-4 text-sm text-muted" role="status">Loading conversation…</p>}
      {expanded && query.isError && <p className="mt-4 text-sm text-red-800" role="alert">{query.error.message}</p>}
      {expanded && query.data && (
        <ClarificationConversation role="manufacturer" userId={manufacturerId} thread={query.data} />
      )}
    </div>
  )
}
