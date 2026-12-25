import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { Building2, CalendarDays, ContactRound, FilePlus2, History, MapPin, Pencil, Save, X } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { getBuyerProfile, saveBuyerProfile } from './api.js'

const inputClassName = 'mt-2 h-11 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud'
const textareaClassName = 'mt-2 w-full rounded-lg border border-line bg-white px-3 py-2.5 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud'

function formatDate(value) {
  if (!value || value.startsWith('0001-')) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium' }).format(new Date(value))
}

function ProfileForm({ profile, queryKey, onSaved, onCancel }) {
  const client = useQueryClient()
  const [notice, setNotice] = useState('')
  const save = useMutation({
    mutationFn: (body) => saveBuyerProfile(profile, body),
    onSuccess: (saved) => {
      client.setQueryData(queryKey, saved)
      setNotice(profile ? 'Organization profile saved.' : 'Organization profile created.')
      onSaved?.()
    },
  })

  function submit(event) {
    event.preventDefault()
    setNotice('')
    const data = new FormData(event.currentTarget)
    save.mutate({
      business_name: data.get('business_name').trim(),
      contact_person: data.get('contact_person').trim(),
      contact_details: data.get('contact_details').trim(),
      district: data.get('district').trim(),
      description: data.get('description').trim(),
    })
  }

  return (
    <form onSubmit={submit} className="rounded-2xl border border-line bg-white p-6">
      <div className="flex items-start gap-3">
        <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-cloud text-brand">
          <Building2 aria-hidden="true" />
        </span>
        <div>
          <h2 className="text-xl font-semibold text-navy">
            {profile ? 'Edit organization profile' : 'Create your organization profile'}
          </h2>
          <p className="mt-1 text-sm leading-6 text-muted">
            Manufacturers see who is behind an RFQ. Keep the business name, contact person, and district current.
          </p>
        </div>
      </div>
      <fieldset disabled={save.isPending} className="mt-6 grid gap-5 sm:grid-cols-2">
        <label className="text-sm font-semibold text-navy">Business name
          <input name="business_name" required maxLength={160} defaultValue={profile?.business_name || ''}
            className={inputClassName} placeholder="Dhaka Components Ltd." />
        </label>
        <label className="text-sm font-semibold text-navy">Contact person
          <input name="contact_person" required maxLength={120} defaultValue={profile?.contact_person || ''}
            className={inputClassName} placeholder="Full name" />
        </label>
        <label className="text-sm font-semibold text-navy">Contact details
          <input name="contact_details" required maxLength={240} defaultValue={profile?.contact_details || ''}
            className={inputClassName} placeholder="Phone or business email" />
        </label>
        <label className="text-sm font-semibold text-navy">District
          <input name="district" required maxLength={120} defaultValue={profile?.district || ''}
            className={inputClassName} placeholder="Dhaka" />
        </label>
        <label className="text-sm font-semibold text-navy sm:col-span-2">Description
          <textarea name="description" required rows={5} maxLength={2000} defaultValue={profile?.description || ''}
            className={textareaClassName}
            placeholder="What the organization buys, the products it makes, and typical order volumes." />
        </label>
      </fieldset>
      <div className="mt-6 space-y-3">
        <RequestError error={save.error} />
        {notice && <p role="status" className="rounded-lg bg-green-50 p-3 text-sm font-medium text-green-800">{notice}</p>}
        <div className="flex flex-wrap gap-3">
          <button type="submit" disabled={save.isPending} className="btn btn-primary">
            <Save size={17} /> {save.isPending ? 'Saving…' : profile ? 'Save profile' : 'Create profile'}
          </button>
          {profile && onCancel && (
            <button type="button" disabled={save.isPending} onClick={onCancel} className="btn btn-secondary">
              <X size={17} /> Cancel
            </button>
          )}
        </div>
      </div>
    </form>
  )
}

function ProfileView({ profile }) {
  return (
    <section aria-label="Organization profile" className="overflow-hidden rounded-2xl border border-line bg-white">
      <div className="bg-navy px-6 py-7 text-white sm:px-8">
        <p className="text-sm font-semibold text-blue-200">Buyer organization</p>
        <h2 className="mt-2 break-words text-3xl font-semibold tracking-[-0.02em]">{profile.business_name}</h2>
        <p className="mt-3 flex items-center gap-2 text-sm text-blue-100">
          <MapPin size={16} aria-hidden="true" /> {profile.district}
        </p>
      </div>
      <div className="p-6">
        <p className="max-w-3xl whitespace-pre-wrap leading-7 text-ink">{profile.description}</p>
        <dl className="mt-6 grid gap-4 border-t border-line pt-6 sm:grid-cols-2">
          <div>
            <dt className="flex items-center gap-2 text-sm font-semibold text-navy">
              <ContactRound size={16} aria-hidden="true" /> Contact person
            </dt>
            <dd className="mt-2 text-sm leading-6 text-muted">{profile.contact_person}</dd>
          </div>
          <div>
            <dt className="flex items-center gap-2 text-sm font-semibold text-navy">
              <ContactRound size={16} aria-hidden="true" /> Contact details
            </dt>
            <dd className="mt-2 break-words text-sm leading-6 text-muted">{profile.contact_details}</dd>
          </div>
          <div>
            <dt className="flex items-center gap-2 text-sm font-semibold text-navy"><CalendarDays size={16} aria-hidden="true" /> Created</dt>
            <dd className="mt-2 text-sm text-muted">{formatDate(profile.created_at)}</dd>
          </div>
          <div>
            <dt className="flex items-center gap-2 text-sm font-semibold text-navy"><History size={16} aria-hidden="true" /> Last updated</dt>
            <dd className="mt-2 text-sm text-muted">{formatDate(profile.updated_at)}</dd>
          </div>
        </dl>
        <div className="mt-6 flex flex-wrap gap-3 border-t border-line pt-6">
          <Link to="/rfqs/new" className="btn btn-primary">
            <FilePlus2 size={17} /> Create RFQ
          </Link>
        </div>
      </div>
    </section>
  )
}

export function BuyerProfilePage() {
  const { user } = useAuth()
  const queryKey = ['buyer-profile', user.id]
  const profileQuery = useQuery({
    queryKey,
    queryFn: ({ signal }) => getBuyerProfile({ signal }),
  })
  const profile = profileQuery.data
  const [editing, setEditing] = useState(false)

  return (
    <WorkspaceContent
      title="Organization profile"
      description="The buyer profile manufacturers use to identify your organization when you invite them to quote."
      actions={profile && !editing && (
        <button type="button" onClick={() => setEditing(true)} className="btn btn-secondary">
          <Pencil size={17} /> Edit profile
        </button>
      )}
    >
      {profileQuery.isPending && (
        <div role="status" aria-label="Loading organization profile" className="space-y-5">
          <div className="h-36 animate-pulse rounded-2xl bg-white" />
          <div className="h-64 animate-pulse rounded-2xl bg-white" />
        </div>
      )}
      {profileQuery.error && (
        <div className="space-y-3">
          <RequestError error={profileQuery.error} />
          <button type="button" onClick={() => profileQuery.refetch()} className="btn btn-secondary">
            Try again
          </button>
        </div>
      )}
      {profileQuery.isSuccess && (
        profile && !editing
          ? <ProfileView profile={profile} />
          : (
            <div className="space-y-5">
              {!profile && (
                <p className="rounded-xl border border-dashed border-line bg-white p-5 text-sm leading-6 text-muted">
                  No organization profile yet. Create one below so manufacturers know who is requesting quotations.
                </p>
              )}
              <ProfileForm
                key={profile?.id || 'new'}
                profile={profile}
                queryKey={queryKey}
                onSaved={() => setEditing(false)}
                onCancel={() => setEditing(false)}
              />
            </div>
          )
      )}
    </WorkspaceContent>
  )
}
