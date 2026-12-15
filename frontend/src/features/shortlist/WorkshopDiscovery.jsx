import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useLocation, useParams } from 'react-router'
import { Heart } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { API_BASE_URL, request } from '../../services/api.js'
import { useShortlist } from './useShortlist.js'

const filters = [
  ['keyword', 'Keyword'],
  ['process', 'Process'],
  ['material', 'Material'],
  ['district', 'District'],
]

function SaveWorkshop({ workshop, shortlist }) {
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

function WorkshopCard({ workshop, shortlist }) {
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

export function WorkshopSearchPage() {
  const [query, setQuery] = useState('')
  const shortlist = useShortlist()
  const results = useQuery({
    queryKey: ['workshop-search', query],
    queryFn: ({ signal }) => request(`/api/workshops?${query}`, { auth: false, signal }),
  })

  function search(event) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    setQuery(new URLSearchParams(filters.map(([field]) => [field, data.get(field).trim()])).toString())
  }

  return (
    <WorkspaceContent title="Search workshops" description="Find approved workshops by process, material, or location."
      actions={<Link className="btn btn-secondary" to="/shortlist">My shortlist</Link>}>
      <form onSubmit={search} className="grid gap-3 rounded-2xl border border-line bg-white p-5 sm:grid-cols-2 lg:grid-cols-5 lg:items-end">
        {filters.map(([name, label]) => (
          <label key={name} className="text-sm font-medium">{label}
            <input name={name} maxLength={100} className="mt-1 block w-full rounded-lg border border-line px-3 py-2.5" />
          </label>
        ))}
        <button type="submit" className="btn btn-primary">Search</button>
      </form>
      <RequestError error={results.error || shortlist.list.error || shortlist.change.error} />
      {results.isPending && <p role="status">Loading workshops…</p>}
      {results.data?.workshops.length === 0 && <p className="rounded-xl border border-dashed border-line bg-white p-5">No approved workshops match these filters.</p>}
      <div className="grid gap-4 md:grid-cols-2">
        {results.data?.workshops.map((workshop) => <WorkshopCard key={workshop.id} workshop={workshop} shortlist={shortlist} />)}
      </div>
    </WorkspaceContent>
  )
}

export function WorkshopProfilePage() {
  const { id } = useParams()
  const shortlist = useShortlist()
  const profile = useQuery({
    queryKey: ['workshop-profile', id],
    queryFn: ({ signal }) => request(`/api/workshops/${id}/public`, { auth: false, signal }),
  })
  const workshop = profile.data

  return (
    <WorkspaceContent title={workshop?.name || 'Workshop profile'} actions={<Link className="btn btn-secondary" to="/search">Search workshops</Link>}>
      <RequestError error={profile.error || shortlist.list.error || shortlist.change.error} />
      {profile.isPending && <p role="status">Loading workshop…</p>}
      {workshop && (
        <div className="space-y-5 rounded-2xl border border-line bg-white p-5">
          <p className="text-sm text-muted">{[workshop.address, workshop.operating_locations].filter(Boolean).join(' · ')}</p>
          {workshop.contact_details && <p>{workshop.contact_details}</p>}
          {workshop.description && <p>{workshop.description}</p>}
          <SaveWorkshop workshop={workshop} shortlist={shortlist} />
          <h2 className="text-lg font-semibold text-navy">Capabilities</h2>
          {workshop.capabilities?.length ? (
            <ul className="grid gap-3 sm:grid-cols-2">
              {workshop.capabilities.map((item) => <li key={item.id} className="rounded-lg bg-cloud p-3">{item.process} · {item.material} · {item.machine_type}</li>)}
            </ul>
          ) : <p className="text-muted">No capabilities listed.</p>}
          {workshop.photos?.length > 0 && (
            <>
              <h2 className="text-lg font-semibold text-navy">Previous work</h2>
              <div className="grid gap-3 sm:grid-cols-2">
                {workshop.photos.map((photo) => (
                  <figure key={photo.id}>
                    <img className="aspect-video w-full rounded-lg object-cover" src={new URL(photo.url, API_BASE_URL).href} alt={photo.caption || 'Previous workshop project'} loading="lazy" />
                    {photo.caption && <figcaption className="mt-1 text-sm text-muted">{photo.caption}</figcaption>}
                  </figure>
                ))}
              </div>
            </>
          )}
        </div>
      )}
    </WorkspaceContent>
  )
}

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
