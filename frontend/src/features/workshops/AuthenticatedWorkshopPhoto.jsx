import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ImageOff } from 'lucide-react'
import { useAuth } from '../../context/useAuth.js'
import { request } from '../../services/api.js'

// Previous-work photos that are not public yet: an <img> cannot send the
// Bearer JWT, so ask the API for a short-lived signed view URL first and
// use that as the source. Owner and administrator views share this; the
// public profile uses the backend content route directly instead.
export function AuthenticatedWorkshopPhoto({ workshopId, photo, alt }) {
  const { user } = useAuth()
  const [failedUrl, setFailedUrl] = useState('')
  const viewUrl = useQuery({
    // The signed URL is a credential issued to this user, so never share a
    // cached one across accounts.
    queryKey: ['workshop-photo-view-url', user?.id, workshopId, photo.id],
    queryFn: ({ signal }) => request(`/api/workshops/${workshopId}/photos/${photo.id}/view-url`, { signal }),
    enabled: Boolean(user),
    // Signed URLs live 15 minutes. Treat one as stale well before that so a
    // remount mints a fresh URL, but do not refetch on window focus: the
    // loaded image is still on screen and a new source would reload the
    // full-size original for nothing.
    staleTime: 5 * 60 * 1000,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
  const src = viewUrl.data?.view_url || ''

  // Loading and error keep the photo's exact box, so the gallery does not
  // move when the image arrives or fails.
  if (viewUrl.isPending || (viewUrl.isFetching && !src)) {
    return (
      <div role="status" className="flex aspect-[4/3] w-full items-center justify-center bg-cloud p-4 text-center text-sm text-muted">
        Loading photo…
      </div>
    )
  }

  if (!src || failedUrl === src) {
    return (
      <div className="flex aspect-[4/3] w-full flex-col items-center justify-center gap-3 bg-cloud p-4 text-center">
        <p className="flex items-center gap-2 text-sm text-muted"><ImageOff size={16} aria-hidden="true" /> Photo unavailable</p>
        <button type="button" onClick={() => viewUrl.refetch()} className="btn btn-secondary px-3">Try again</button>
      </div>
    )
  }

  return (
    <img
      src={src}
      alt={alt}
      className="aspect-[4/3] w-full object-cover"
      loading="lazy"
      onError={() => setFailedUrl(src)}
    />
  )
}
