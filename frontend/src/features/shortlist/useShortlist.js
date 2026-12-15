import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { request } from '../../services/api.js'
import { useAuth } from '../../context/useAuth.js'
import { useToast } from '../../components/toast-context.js'

export function shortlistRecipientsKey(buyerId) {
  return ['shortlist-recipients', buyerId]
}

export function getShortlistRecipients(signal) {
  return request('/api/buyer/shortlist/recipients', { signal })
}

export function useShortlist() {
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const notify = useToast()
  const queryKey = ['shortlist', user?.id]
  const list = useQuery({
    queryKey,
    enabled: user?.role === 'buyer',
    queryFn: ({ signal }) => request('/api/buyer/shortlist', { signal }),
  })
  const change = useMutation({
    mutationFn: ({ id, saved }) => saved
      ? request(`/api/buyer/shortlist/${id}`, { method: 'DELETE' })
      : request('/api/buyer/shortlist', { method: 'POST', body: { workshop_id: id } }),
    onSuccess: (_, { saved }) => notify(saved ? 'Removed from shortlist.' : 'Saved to shortlist.'),
    onSettled: () => Promise.all([
      queryClient.invalidateQueries({ queryKey }),
      queryClient.invalidateQueries({ queryKey: shortlistRecipientsKey(user?.id) }),
    ]),
  })

  return { list, change }
}
