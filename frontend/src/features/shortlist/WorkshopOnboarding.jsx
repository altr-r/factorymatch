import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { request } from '../../services/api.js'

const fields = [
  ['name', 'Workshop name'],
  ['address', 'Address'],
  ['operating_locations', 'Operating areas'],
  ['contact_details', 'Contact information'],
]

function WorkshopForm({ workshop, queryKey }) {
  const client = useQueryClient()
  const save = useMutation({
    mutationFn: (body) => request(workshop ? `/api/workshops/${workshop.id}` : '/api/workshops', {
      method: workshop ? 'PUT' : 'POST',
      body,
    }),
    onSuccess: (saved) => client.setQueryData(queryKey, saved),
  })

  function submit(event) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    save.mutate(Object.fromEntries(Array.from(data, ([name, value]) => [name, value.trim()])))
  }

  return (
    <form className="space-y-4 rounded-2xl border border-line bg-white p-5" onSubmit={submit}>
      {workshop && <p className="text-sm text-muted">Verification status <strong className="capitalize text-navy">{(workshop.verification_status || 'pending').replaceAll('-', ' ')}</strong></p>}
      {workshop?.verification_note && <p className="text-sm text-muted">{workshop.verification_note}</p>}
      <fieldset className="grid gap-4 sm:grid-cols-2" disabled={save.isPending}>
        {fields.map(([name, label]) => (
          <label key={name} className="text-sm font-medium">{label}
            <input className="mt-1 block w-full rounded-lg border border-line px-3 py-2" name={name} required={name === 'name' || name === 'address'} defaultValue={workshop?.[name]} />
          </label>
        ))}
        <label className="text-sm font-medium sm:col-span-2">Description
          <textarea className="mt-1 block w-full rounded-lg border border-line px-3 py-2" rows={4} name="description" defaultValue={workshop?.description} />
        </label>
      </fieldset>
      <RequestError error={save.error} />
      {save.isSuccess && <p className="text-sm text-success" role="status">Workshop saved.</p>}
      <button type="submit" className="btn btn-primary disabled:opacity-50" disabled={save.isPending}>{save.isPending ? 'Saving…' : 'Save workshop'}</button>
    </form>
  )
}

export function MyWorkshopPage() {
  const { user } = useAuth()
  const queryKey = ['my-workshop-profile', user.id]
  const profile = useQuery({
    queryKey,
    async queryFn({ signal }) {
      try {
        return await request('/api/manufacturer/workshop', { signal })
      } catch (error) {
        if (error.status === 404) return null
        throw error
      }
    },
  })
  return (
    <WorkspaceContent title="My workshop" description="Add your workshop details for administrator approval."
      actions={profile.data && <Link className="btn btn-secondary" to="/capabilities">Manage capabilities</Link>}>
      {profile.isPending && <p role="status">Loading workshop…</p>}
      <RequestError error={profile.error} />
      {profile.isSuccess && <WorkshopForm key={profile.data?.id || 'new'} workshop={profile.data} queryKey={queryKey} />}
    </WorkspaceContent>
  )
}

export function WorkshopVerificationPage() {
  const { user } = useAuth()
  const client = useQueryClient()
  const key = ['workshop-verification', user.id]
  const workshops = useQuery({ queryKey: key, queryFn: ({ signal }) => request('/api/admin/workshops', { signal }) })
  const approve = useMutation({
    mutationFn: (id) => request(`/api/admin/workshops/${id}/verify`, { method: 'POST', body: { action: 'approve' } }),
    onSuccess: () => client.invalidateQueries({ queryKey: key }),
  })

  return (
    <WorkspaceContent title="Workshop verification" description="Review profiles and approve the workshops buyers can discover.">
      <RequestError error={workshops.error || approve.error} />
      {workshops.isPending && <p role="status">Loading workshops…</p>}
      {workshops.data?.length === 0 && <p>No workshops have been submitted for review.</p>}
      {workshops.data?.length > 0 && (
        <ul className="divide-y divide-line rounded-2xl border border-line bg-white">
          {workshops.data.map((workshop) => (
            <li key={workshop.id} className="flex flex-wrap items-center justify-between gap-4 p-5">
              <div>
                <h2 className="font-semibold text-navy">{workshop.name}</h2>
                <p className="mt-1 text-sm text-muted">{workshop.address} · {workshop.owner_name}</p>
                {workshop.description && <p className="mt-2 text-sm">{workshop.description}</p>}
              </div>
              {workshop.verified && workshop.verification_status === 'approved' ? <span className="text-sm font-medium text-success">Approved</span> :
                <button type="button" className="btn btn-primary disabled:opacity-50" disabled={approve.isPending}
                  aria-label={`Approve workshop: ${workshop.name}`} onClick={() => approve.mutate(workshop.id)}>Approve workshop</button>}
            </li>
          ))}
        </ul>
      )}
    </WorkspaceContent>
  )
}
