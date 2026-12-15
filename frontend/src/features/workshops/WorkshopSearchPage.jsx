import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { request } from '../../services/api.js'
import { useShortlist } from '../shortlist/useShortlist.js'
import { WorkshopCard } from './WorkshopCard.jsx'

const filters = [
  ['keyword', 'Keyword'],
  ['process', 'Process'],
  ['material', 'Material'],
  ['district', 'District'],
]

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

