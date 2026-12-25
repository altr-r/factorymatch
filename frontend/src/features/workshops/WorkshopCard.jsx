import { Link, useLocation } from 'react-router'
import { Heart } from 'lucide-react'
import { useAuth } from '../../context/useAuth.js'
import { monogram } from '../../components/monogram.js'

export function SaveWorkshop({ workshop, shortlist, className = '' }) {
  const { user, loading } = useAuth()
  const { pathname, search } = useLocation()
  if (loading) return null
  if (!user) return <Link className={`btn btn-secondary ${className}`} to="/login" state={{ from: pathname + search }}>Sign in to shortlist</Link>
  if (user.role !== 'buyer') return null

  const { list, change } = shortlist
  const saved = list.data?.some((item) => item.id === workshop.id) || false
  const label = saved ? 'Remove from shortlist' : 'Save to shortlist'
  return (
    <button type="button" className={`btn btn-secondary disabled:opacity-50 ${className}`} aria-label={`${label}: ${workshop.name}`}
      disabled={!list.isSuccess || change.isPending} onClick={() => change.mutate({ id: workshop.id, saved })}>
      <Heart size={17} aria-hidden="true" fill={saved ? 'currentColor' : 'none'} />
      {label}
    </button>
  )
}

export function WorkshopCard({ workshop, shortlist }) {
  const { initials, color } = monogram(workshop.name)
  const location = [workshop.district, workshop.division].filter(Boolean).join(', ') || workshop.address
  const capabilities = workshop.capabilities || []
  return (
    <article className="flex flex-col justify-between gap-4 rounded-2xl border border-line bg-white p-5">
      <div>
        <div className="flex items-center gap-3">
          <span aria-hidden="true" style={{ backgroundColor: color }} className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl text-sm font-semibold text-white">{initials}</span>
          <div className="min-w-0">
            <h2 className="truncate text-lg font-semibold text-navy"><Link className="hover:underline" to={`/workshops/${workshop.id}`}>{workshop.name}</Link></h2>
            {location && <p className="truncate text-sm text-muted">{location}</p>}
          </div>
        </div>
        {workshop.operating_locations && <p className="mt-3 text-sm text-muted"><span className="font-medium text-navy">Serves:</span> {workshop.operating_locations}</p>}
        <p className="mt-3 line-clamp-3 min-h-[3.75rem] text-sm leading-5 text-ink">{workshop.description || 'No description published yet.'}</p>
        <div className="mt-3 flex min-h-7 flex-wrap content-start gap-2">
          {capabilities.length ? (<>
            {capabilities.slice(0, 2).map((capability) => (
              <span key={capability.id} className="rounded-md bg-cloud px-2 py-1 text-xs">{capability.process} · {capability.material}</span>
            ))}
            {capabilities.length > 2 && <span className="rounded-md bg-cloud px-2 py-1 text-xs font-medium text-navy">+{capabilities.length - 2} more</span>}
          </>) : <span className="px-1 py-1 text-xs text-muted">No capabilities published</span>}
        </div>
      </div>
      <div className="flex items-center gap-3">
        <Link className="btn btn-primary flex-1" to={`/workshops/${workshop.id}`}>View workshop</Link>
        <SaveWorkshop workshop={workshop} shortlist={shortlist} className="flex-1" />
      </div>
    </article>
  )
}

