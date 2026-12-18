import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { BadgeCheck, Building2, Camera, ClipboardCheck, ContactRound, Eye, ImagePlus, MapPin, Pencil, Save, Trash2, X } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { API_BASE_URL, request } from '../../services/api.js'
import { AuthenticatedWorkshopPhoto } from './AuthenticatedWorkshopPhoto.jsx'

const statusCopy = {
  pending: ['Pending review', 'Your workshop is waiting for administrator review. Buyers cannot discover it yet.'],
  'under-review': ['Under review', 'An administrator is reviewing your registration details and previous-work photos.'],
  'correction-requested': ['Correction requested', 'Update the profile using the administrator note, then save it for another review.'],
  approved: ['Approved', 'Your workshop is verified, discoverable by buyers, and eligible for RFQ invitations.'],
  rejected: ['Rejected', 'Your workshop is not discoverable. Review the administrator note before updating the profile.'],
}

const statusStyles = {
  pending: 'bg-amber-50 text-amber-800 ring-amber-200',
  'under-review': 'bg-blue-50 text-blue-800 ring-blue-200',
  'correction-requested': 'bg-orange-50 text-orange-800 ring-orange-200',
  approved: 'bg-green-50 text-green-800 ring-green-200',
  rejected: 'bg-red-50 text-red-800 ring-red-200',
}

const inputClassName = 'mt-2 h-11 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud'

function formatDate(value) {
  if (!value) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium' }).format(new Date(value))
}

function VerificationPanel({ workshop }) {
  const status = workshop?.verification_status || 'pending'
  const [title, body] = statusCopy[status] || statusCopy.pending
  return (
    <section aria-label="Verification status" className="rounded-2xl bg-navy p-6 text-white">
      <div className="flex items-start justify-between gap-4">
        <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-white/10">
          {status === 'approved' ? <BadgeCheck aria-hidden="true" /> : <ClipboardCheck aria-hidden="true" />}
        </span>
        <span className={`rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ${statusStyles[status] || statusStyles.pending}`}>{title}</span>
      </div>
      <h2 className="mt-5 text-xl font-semibold">{workshop ? title : 'Create your workshop profile'}</h2>
      <p className="mt-2 text-sm leading-6 text-blue-100">
        {workshop ? body : 'Add the registration details buyers and administrators need to identify your workshop.'}
      </p>
      {workshop?.verification_note && (
        <div className="mt-5 rounded-xl bg-white/10 p-4 text-sm">
          <p className="font-semibold">Administrator note</p>
          <p className="mt-1 whitespace-pre-wrap leading-6 text-blue-100">{workshop.verification_note}</p>
        </div>
      )}
      {workshop && (
        <dl className="mt-5 space-y-3 border-t border-white/15 pt-4 text-sm">
          <div className="flex justify-between gap-4"><dt className="text-blue-100">Submitted</dt><dd className="font-medium">{formatDate(workshop.created_at)}</dd></div>
          <div className="flex justify-between gap-4"><dt className="text-blue-100">Last updated</dt><dd className="font-medium">{formatDate(workshop.updated_at)}</dd></div>
          <div className="flex justify-between gap-4"><dt className="text-blue-100">Verified</dt><dd className="font-medium">{workshop.verified_at ? formatDate(workshop.verified_at) : 'Not approved'}</dd></div>
        </dl>
      )}
      {workshop?.verification_status === 'approved' && (
        <Link to={`/workshops/${workshop.id}`} className="btn btn-light mt-5 w-full"><Eye size={17} /> View public profile</Link>
      )}
    </section>
  )
}

function WorkshopForm({ workshop, queryKey, onSaved, onCancel }) {
  const client = useQueryClient()
  const [notice, setNotice] = useState('')
  const save = useMutation({
    mutationFn: (body) => request(workshop ? `/api/workshops/${workshop.id}` : '/api/workshops', {
      method: workshop ? 'PUT' : 'POST',
      body,
    }),
    onSuccess: async (saved) => {
      client.setQueryData(queryKey, saved)
      setNotice(workshop ? 'Workshop profile saved.' : 'Workshop created and submitted for review.')
      await client.invalidateQueries({ queryKey: ['workshop-search'] })
      onSaved?.()
    },
  })

  function submit(event) {
    event.preventDefault()
    setNotice('')
    const data = new FormData(event.currentTarget)
    save.mutate({
      name: data.get('name').trim(),
      address: data.get('address').trim(),
      operating_locations: data.get('operating_locations').trim(),
      contact_details: data.get('contact_details').trim(),
      description: data.get('description').trim(),
    })
  }

  return (
    <form onSubmit={submit} className="rounded-2xl border border-line bg-white p-6">
      <div className="flex items-start gap-3">
        <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-cloud text-brand"><Building2 aria-hidden="true" /></span>
        <div>
          <h2 className="text-xl font-semibold text-navy">Registration details</h2>
          <p className="mt-1 text-sm leading-6 text-muted">Name and address are required. Keep operating areas and contact information current for buyers.</p>
        </div>
      </div>
      <fieldset disabled={save.isPending} className="mt-6 grid gap-5 sm:grid-cols-2">
        <label className="text-sm font-semibold text-navy">Workshop name
          <input name="name" required maxLength={160} defaultValue={workshop?.name || ''} className={inputClassName} placeholder="Precision Works Ltd." />
        </label>
        <label className="text-sm font-semibold text-navy">Address
          <input name="address" required maxLength={240} defaultValue={workshop?.address || ''} className={inputClassName} placeholder="Gazipur, Dhaka" />
        </label>
        <label className="text-sm font-semibold text-navy">Operating areas
          <input name="operating_locations" maxLength={240} defaultValue={workshop?.operating_locations || ''} className={inputClassName} placeholder="Dhaka, Gazipur, Narayanganj" />
        </label>
        <label className="text-sm font-semibold text-navy">Contact information
          <input name="contact_details" maxLength={240} defaultValue={workshop?.contact_details || ''} className={inputClassName} placeholder="Phone or business email" />
        </label>
        <label className="text-sm font-semibold text-navy sm:col-span-2">Description
          <textarea name="description" rows={5} maxLength={2000} defaultValue={workshop?.description || ''}
            className="mt-2 w-full rounded-lg border border-line bg-white px-3 py-2.5 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud"
            placeholder="What the workshop manufactures, its production strengths, and the work it accepts." />
        </label>
      </fieldset>
      <div className="mt-6 space-y-3">
        <RequestError error={save.error} />
        {notice && <p role="status" className="rounded-lg bg-green-50 p-3 text-sm font-medium text-green-800">{notice}</p>}
        <div className="flex flex-wrap gap-3">
          <button type="submit" disabled={save.isPending} className="btn btn-primary">
            <Save size={17} /> {save.isPending ? 'Saving…' : workshop ? 'Save profile' : 'Create workshop'}
          </button>
          {workshop && onCancel && <button type="button" disabled={save.isPending} onClick={onCancel} className="btn btn-secondary"><X size={17} /> Cancel</button>}
        </div>
      </div>
    </form>
  )
}

async function uploadPhoto(workshopId, file, caption) {
  const body = new FormData()
  body.append('photo', file)
  body.append('caption', caption)
  const response = await fetch(`${API_BASE_URL}/api/workshops/${workshopId}/photos`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${localStorage.getItem('token') || ''}` },
    body,
  })
  const payload = await response.json().catch(() => null)
  if (!response.ok) throw new Error(payload?.error || `Photo upload failed (${response.status})`)
  return payload
}

function PhotoManager({ workshop }) {
  const { user } = useAuth()
  const client = useQueryClient()
  const [file, setFile] = useState(null)
  const [caption, setCaption] = useState('')
  const [preview, setPreview] = useState('')
  const [notice, setNotice] = useState('')
  const [confirmingId, setConfirmingId] = useState(null)
  const photosKey = ['my-workshop-photos', user.id, workshop.id]
  // The owner's own list, at any verification status, so photos survive a
  // reload and old ones can still be deleted.
  const photosQuery = useQuery({
    queryKey: photosKey,
    queryFn: ({ signal }) => request('/api/manufacturer/workshop/photos', { signal }),
  })
  const photos = Array.isArray(photosQuery.data) ? photosQuery.data : []

  useEffect(() => () => {
    if (preview) URL.revokeObjectURL(preview)
  }, [preview])

  const upload = useMutation({
    mutationFn: () => uploadPhoto(workshop.id, file, caption.trim()),
    onSuccess: async () => {
      setFile(null)
      setCaption('')
      setPreview('')
      setNotice('Photo uploaded.')
      await client.invalidateQueries({ queryKey: photosKey })
    },
  })
  const remove = useMutation({
    mutationFn: (photoId) => request(`/api/workshops/${workshop.id}/photos/${photoId}`, { method: 'DELETE' }),
    onSuccess: async () => {
      setConfirmingId(null)
      setNotice('Photo deleted.')
      await client.invalidateQueries({ queryKey: photosKey })
    },
  })

  function chooseFile(event) {
    const next = event.target.files?.[0] || null
    if (preview) URL.revokeObjectURL(preview)
    setFile(next)
    setPreview(next ? URL.createObjectURL(next) : '')
    setNotice('')
  }

  return (
    <section aria-label="Previous-work photos" className="rounded-2xl border border-line bg-white p-6">
      <div className="flex items-start gap-3">
        <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-cloud text-brand"><Camera aria-hidden="true" /></span>
        <div>
          <h2 className="text-xl font-semibold text-navy">Previous-work photos</h2>
          <p className="mt-1 text-sm leading-6 text-muted">Upload JPG, PNG, or WebP images up to 10 MB. Administrators can review them before approval; buyers see them on the approved public profile.</p>
        </div>
      </div>
      <form className="mt-6 grid gap-5 lg:grid-cols-[minmax(0,1fr)_240px]" onSubmit={(event) => { event.preventDefault(); const form = event.currentTarget; if (file) upload.mutate(undefined, { onSuccess: () => form.reset() }) }}>
        <div className="space-y-4">
          <label className="block text-sm font-semibold text-navy">Photo
            <input type="file" accept="image/jpeg,image/png,image/webp" required onChange={chooseFile}
              className="mt-2 block w-full rounded-lg border border-dashed border-line bg-cloud px-3 py-3 text-sm file:mr-3 file:rounded-md file:border-0 file:bg-navy file:px-3 file:py-2 file:font-semibold file:text-white" />
          </label>
          <label className="block text-sm font-semibold text-navy">Caption
            <input value={caption} onChange={(event) => setCaption(event.target.value)} maxLength={300} className={inputClassName} placeholder="CNC-machined aluminium enclosure" />
          </label>
          <RequestError error={upload.error || remove.error} />
          {notice && <p role="status" className="rounded-lg bg-green-50 p-3 text-sm font-medium text-green-800">{notice}</p>}
          <button type="submit" disabled={!file || upload.isPending} className="btn btn-primary">
            <ImagePlus size={17} /> {upload.isPending ? 'Uploading…' : 'Upload photo'}
          </button>
        </div>
        <div className="overflow-hidden rounded-xl border border-line bg-cloud">
          {preview ? <img src={preview} alt="Selected previous-work preview" className="aspect-[4/3] w-full object-cover" />
            : <div className="flex aspect-[4/3] items-center justify-center p-6 text-center text-sm text-muted">Selected photo preview</div>}
        </div>
      </form>
      <div className="mt-6 border-t border-line pt-5">
        <h3 className="font-semibold text-navy">Your photos</h3>
        {photosQuery.isPending && <p role="status" className="mt-3 text-sm text-muted">Loading photos…</p>}
        {photosQuery.error && <div className="mt-3"><RequestError error={photosQuery.error} /></div>}
        {photosQuery.isSuccess && photos.length === 0 && (
          <p className="mt-3 rounded-xl border border-dashed border-line bg-cloud p-5 text-sm text-muted">No previous-work photos yet. Upload one above so administrators and, after approval, buyers can see the work this workshop has done.</p>
        )}
        {photos.length > 0 && (
          <ul className="mt-3 grid gap-3 sm:grid-cols-2">
            {photos.map((photo) => (
              <li key={photo.id} className="overflow-hidden rounded-xl border border-line">
                <AuthenticatedWorkshopPhoto workshopId={workshop.id} photo={photo} alt={photo.caption || 'Previous work'} />
                <div className="flex items-center justify-between gap-3 p-3">
                  <p className="min-w-0 truncate text-sm text-muted" title={photo.caption || undefined}>{photo.caption || 'Previous work'}</p>
                  {confirmingId === photo.id ? (
                    <span className="flex shrink-0 gap-2">
                      <button type="button" disabled={remove.isPending} onClick={() => remove.mutate(photo.id)} className="btn bg-red-700 px-3 text-white hover:bg-red-800">Delete</button>
                      <button type="button" disabled={remove.isPending} onClick={() => setConfirmingId(null)} className="btn btn-secondary px-3">Cancel</button>
                    </span>
                  ) : (
                    <button type="button" onClick={() => setConfirmingId(photo.id)} className="btn btn-secondary px-3" aria-label={`Delete photo ${photo.caption || photo.id}`}><Trash2 size={16} /></button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
      {workshop.verification_status === 'approved' && (
        <Link to={`/workshops/${workshop.id}`} className="text-link mt-5"><Eye size={17} /> Review photos on public profile</Link>
      )}
    </section>
  )
}


function ProfileView({ workshop, onEdit }) {
  const capabilities = useQuery({
    queryKey: ['capabilities', workshop.id],
    queryFn: ({ signal }) => request(`/api/workshops/${workshop.id}/capabilities`, { signal }),
  })
  const status = workshop.verification_status || 'pending'
  const [statusTitle] = statusCopy[status] || statusCopy.pending
  return (
    <div className="space-y-5">
      <section aria-label="Workshop profile" className="overflow-hidden rounded-2xl border border-line bg-white">
        <div className="bg-navy px-6 py-7 text-white">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div className="min-w-0">
              <p className="text-sm font-semibold text-blue-200">Manufacturer workshop</p>
              <h2 className="mt-2 break-words text-3xl font-semibold tracking-[-0.02em]">{workshop.name}</h2>
              <p className="mt-3 flex items-center gap-2 text-sm text-blue-100"><MapPin size={16} /> {workshop.address}</p>
            </div>
            <span className={`rounded-full px-3 py-1.5 text-xs font-semibold ring-1 ring-inset ${statusStyles[status] || statusStyles.pending}`}>{statusTitle}</span>
          </div>
        </div>
        <div className="p-6">
          {workshop.description ? <p className="max-w-3xl whitespace-pre-wrap leading-7 text-ink">{workshop.description}</p>
            : <p className="text-muted">No workshop description has been added yet.</p>}
          <dl className="mt-6 grid gap-4 border-t border-line pt-6 sm:grid-cols-2">
            <div><dt className="flex items-center gap-2 text-sm font-semibold text-navy"><MapPin size={16} /> Operating areas</dt><dd className="mt-2 text-sm leading-6 text-muted">{workshop.operating_locations || 'Not specified'}</dd></div>
            <div><dt className="flex items-center gap-2 text-sm font-semibold text-navy"><ContactRound size={16} /> Contact</dt><dd className="mt-2 break-words text-sm leading-6 text-muted">{workshop.contact_details || 'Not specified'}</dd></div>
            <div><dt className="text-sm font-semibold text-navy">Submitted</dt><dd className="mt-2 text-sm text-muted">{formatDate(workshop.created_at)}</dd></div>
            <div><dt className="text-sm font-semibold text-navy">Last updated</dt><dd className="mt-2 text-sm text-muted">{formatDate(workshop.updated_at)}</dd></div>
          </dl>
          <div className="mt-6 flex flex-wrap gap-3 border-t border-line pt-6">
            <button type="button" onClick={onEdit} className="btn btn-primary"><Pencil size={17} /> Edit profile</button>
            <Link to="/capabilities" className="btn btn-secondary">Manage capabilities</Link>
            {status === 'approved' && <Link to={`/workshops/${workshop.id}`} className="btn btn-secondary"><Eye size={17} /> View public profile</Link>}
          </div>
        </div>
      </section>
      <section aria-label="Capabilities summary" className="rounded-2xl border border-line bg-white p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-xl font-semibold text-navy">Capabilities</h2>
          <Link to="/capabilities" className="text-link">Manage capabilities</Link>
        </div>
        <RequestError error={capabilities.error} />
        {capabilities.isPending && <p role="status" className="mt-4 text-muted">Loading capabilities…</p>}
        {capabilities.data?.length === 0 && <p className="mt-4 text-muted">No capabilities recorded yet. Add processes and materials so buyers can match RFQs to this workshop.</p>}
        {capabilities.data?.length > 0 && (
          <ul className="mt-4 grid gap-3 sm:grid-cols-2">
            {capabilities.data.map((capability) => (
              <li key={capability.id} className="rounded-xl bg-cloud p-4">
                <p className="font-semibold text-navy">{capability.process}</p>
                <p className="mt-1 text-sm text-muted">{[capability.material, capability.machine_type].filter(Boolean).join(' · ')}</p>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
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
  const workshop = profile.data
  const [editing, setEditing] = useState(false)

  return (
    <WorkspaceContent
      title="My workshop"
      description="Maintain the registration profile administrators review and buyers use to evaluate your workshop."
      actions={workshop && <Link className="btn btn-secondary" to="/capabilities">Manage capabilities</Link>}
    >
      {profile.isPending && <p role="status" className="text-muted">Loading workshop…</p>}
      <RequestError error={profile.error} />
      {profile.isSuccess && (
        <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_340px]">
          <div className="space-y-5">
            {workshop && !editing ? <ProfileView workshop={workshop} onEdit={() => setEditing(true)} />
              : <WorkshopForm key={workshop?.id || 'new'} workshop={workshop} queryKey={queryKey} onSaved={() => setEditing(false)} onCancel={() => setEditing(false)} />}
            {workshop ? <PhotoManager workshop={workshop} /> : (
              <section className="rounded-2xl border border-dashed border-line bg-white p-6">
                <div className="flex gap-3">
                  <MapPin className="mt-0.5 shrink-0 text-brand" aria-hidden="true" />
                  <div>
                    <h2 className="font-semibold text-navy">Photos come after registration</h2>
                    <p className="mt-1 text-sm leading-6 text-muted">Create the workshop first, then upload previous-work photos for administrator review.</p>
                  </div>
                </div>
              </section>
            )}
          </div>
          <VerificationPanel workshop={workshop} />
        </div>
      )}
    </WorkspaceContent>
  )
}
