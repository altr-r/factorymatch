import { Link, useLocation } from 'react-router'
import { Heart } from 'lucide-react'
import { useAuth } from '../../context/useAuth.js'

export function SaveWorkshop({ workshop, shortlist }) {
  const { user, loading } = useAuth()
  const { pathname, search } = useLocation()
  if (loading) return null
  if (!user) return <Link className="text-link" to="/login" state={{ from: pathname + search }}>Sign in to shortlist</Link>
  if (user.role !== 'buyer') return null

  const { list, change } = shortlist
  const saved = list.data?.some((item) => item.id === workshop.id) || false
  const label = saved ? 'Remove from shortlist' : 'Save to shortlist'
  return (
    <button type="button" className="btn btn-secondary disabled:opacity-50" aria-label={`${label}: ${workshop.name}`}
      disabled={!list.isSuccess || change.isPending} onClick={() => change.mutate({ id: workshop.id, saved })}>
      <Heart size={17} aria-hidden="true" fill={saved ? 'currentColor' : 'none'} />
      {label}
    </button>
  )
}

export function WorkshopCard({ workshop, shortlist }) {
  return (
    <article className="flex flex-col justify-between gap-4 rounded-2xl border border-line bg-white p-5">
      <div>
        <h2 className="text-lg font-semibold text-navy"><Link className="hover:underline" to={`/workshops/${workshop.id}`}>{workshop.name}</Link></h2>
        <p className="mt-1 text-sm text-muted">{[workshop.address, workshop.operating_locations].filter(Boolean).join(' · ')}</p>
        {workshop.description && <p className="mt-3 text-sm text-ink">{workshop.description}</p>}
        {workshop.capabilities?.length > 0 && (
          <ul className="mt-3 flex flex-wrap gap-2">
            {workshop.capabilities.map((capability) => (
              <li key={capability.id} className="rounded-md bg-cloud px-2 py-1 text-xs">{capability.process} · {capability.material}</li>
            ))}
          </ul>
        )}
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <Link className="text-link" to={`/workshops/${workshop.id}`}>View workshop</Link>
        <SaveWorkshop workshop={workshop} shortlist={shortlist} />
      </div>
    </article>
  )
}

