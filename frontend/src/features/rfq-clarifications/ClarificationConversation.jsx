import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  createBuyerRFQClarification,
  createManufacturerClarification,
} from '../../services/api.js'

export default function ClarificationConversation({ role, rfqId, userId, thread }) {
  const queryClient = useQueryClient()
  const [message, setMessage] = useState('')
  const buyerQueryKey = ['buyer-rfq-clarifications', userId, rfqId]
  const manufacturerQueryKey = ['manufacturer-clarification-thread', userId, thread.invitation_id]
  const mutation = useMutation({
    mutationFn: (value) => role === 'buyer'
      ? createBuyerRFQClarification(rfqId, thread.invitation_id, value)
      : createManufacturerClarification(thread.invitation_id, value),
    onSuccess: async () => {
      setMessage('')
      await queryClient.invalidateQueries({ queryKey: buyerQueryKey })
      await queryClient.invalidateQueries({ queryKey: manufacturerQueryKey })
    },
  })

  function submitMessage(event) {
    event.preventDefault()
    const trimmed = message.trim()
    if (trimmed && thread.can_send) mutation.mutate(trimmed)
  }

  return (
    <div className="mt-4">
      {thread.messages_truncated && (
        <p className="mb-3 rounded-lg bg-amber-50 p-3 text-sm text-amber-900" role="status">
          Showing the latest {thread.message_limit} of {thread.total_messages} messages.
        </p>
      )}
      {thread.messages.length === 0 ? (
        <p className="rounded-lg border border-dashed border-line p-4 text-sm text-muted">
          {role === 'manufacturer' && thread.can_send
            ? 'No messages yet. Send the first question to start this conversation.'
            : 'No questions yet. The manufacturer can start this conversation from its invitation.'}
        </p>
      ) : (
        <ol aria-label={`Conversation with ${thread.workshop_name}`} className="space-y-3">
          {thread.messages.map((item) => {
            const fromBuyer = item.sender_role === 'buyer'
            return (
              <li
                key={item.id}
                className={`max-w-3xl rounded-xl border p-4 ${fromBuyer ? 'ml-auto border-blue-200 bg-blue-50' : 'mr-auto border-line bg-cloud'}`}
              >
                <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                  <p className="text-sm font-semibold text-navy">
                    {fromBuyer ? 'Buyer' : 'Manufacturer'} · {item.sender_name}
                  </p>
                  <time className="text-xs text-muted" dateTime={item.created_at}>
                    {new Date(item.created_at).toLocaleString()}
                  </time>
                </div>
                <p className="mt-2 whitespace-pre-wrap break-words text-sm text-ink">{item.message}</p>
              </li>
            )
          })}
        </ol>
      )}

      {thread.can_send ? (
        <form className="mt-4" onSubmit={submitMessage}>
          <label className="block text-sm font-medium text-ink">
            {role === 'buyer' ? 'Reply to the manufacturer' : 'Ask the buyer a question'}
            <textarea
              className="mt-1.5 min-h-24 w-full rounded-lg border border-line px-3 py-2.5"
              value={message}
              onChange={(event) => setMessage(event.target.value)}
              maxLength={4000}
              required
              aria-describedby={`clarification-count-${thread.invitation_id}`}
            />
          </label>
          <div className="mt-2 flex flex-wrap items-center justify-between gap-3">
            <span id={`clarification-count-${thread.invitation_id}`} className="text-xs text-muted">
              {message.length}/4000 characters
            </span>
            <button
              className="btn btn-primary"
              type="submit"
              disabled={!message.trim() || mutation.isPending}
            >
              {mutation.isPending ? 'Sending…' : role === 'buyer' ? 'Send reply' : 'Send question'}
            </button>
          </div>
          {mutation.isError && <p className="mt-3 text-sm text-red-800" role="alert">{mutation.error.message}</p>}
          {mutation.isSuccess && <p className="mt-3 text-sm text-success" role="status">Message sent.</p>}
        </form>
      ) : (
        <p className="mt-4 rounded-lg bg-amber-50 p-3 text-sm text-amber-900">
          {role === 'buyer' && thread.messages.length === 0
            ? 'Waiting for the invited manufacturer to ask a question.'
            : 'This conversation is read-only because the invitation or RFQ is no longer accepting messages.'}
        </p>
      )}
    </div>
  )
}
