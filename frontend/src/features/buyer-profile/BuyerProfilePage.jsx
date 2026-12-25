import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import { Building2, CalendarDays, ContactRound, FilePlus2, Heart, History, Mail, MapPin, Package, Pencil, Save, ScrollText, X } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { getBuyerProfile, saveBuyerProfile } from './api.js'
import { buyerRFQsKey, listBuyerRFQs } from '../rfq-status/rfqQueries.js'
import { listOrders } from '../orders/api.js'
import { request } from '../../services/api.js'

const monogramColors = ['#1e3a5f', '#2563eb', '#0e7490', '#1d4ed8', '#155e75', '#334155']
function monogram(name) {
  const words = name.trim().split(/\s+/).filter(Boolean)
  const initials = words.slice(0, 2).map((word) => word[0]).join('') || '?'
  let hash = 0
  for (const ch of name) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0
  return { initials: initials.toUpperCase(), color: monogramColors[hash % monogramColors.length] }
}

const inputClassName = 'mt-2 h-11 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud'
const textareaClassName = 'mt-2 w-full rounded-lg border border-line bg-white px-3 py-2.5 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud'

function formatDate(value) {
  if (!value || value.startsWith('0001-')) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium' }).format(new Date(value))
}

function hasDate(value) {
  return Boolean(value && !value.startsWith('0001-'))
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

function Stat({ icon: Icon, label, value, to }) {
  return (
    <Link to={to} className="group flex items-center gap-3 rounded-xl border border-line bg-white p-4 transition-[border-color,transform] duration-150 ease-out hover:border-brand/40 active:scale-[0.99]">
      <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-cloud text-brand"><Icon size={18} aria-hidden="true" /></span>
      <span>
        <span className="block text-xl font-semibold leading-6 text-navy">{value}</span>
        <span className="block text-sm text-muted">{label}</span>
      </span>
    </Link>
  )
}

function ProfileView({ profile, userId }) {
  const { initials, color } = monogram(profile.business_name)
  const rfqs = useQuery({ queryKey: buyerRFQsKey(userId), queryFn: ({ signal }) => listBuyerRFQs(signal) })
  const orders = useQuery({ queryKey: ['orders', userId], queryFn: ({ signal }) => listOrders({ signal }) })
  const shortlist = useQuery({ queryKey: ['buyer-shortlist', userId], queryFn: ({ signal }) => request('/api/buyer/shortlist', { signal }) })
  const count = (q, fn) => (q.isSuccess ? fn(q.data) : '—')
  const openRfqs = count(rfqs, (d) => (Array.isArray(d) ? d.filter((r) => r.status === 'open').length : '—'))
  const totalRfqs = count(rfqs, (d) => (Array.isArray(d) ? d.length : '—'))
  const orderCount = count(orders, (d) => d.length)
  const shortlistCount = count(shortlist, (d) => (Array.isArray(d) ? d.length : '—'))

  return (
    <div className="space-y-5">
      <section aria-label="Organization profile" className="overflow-hidden rounded-2xl border border-line bg-white">
        <div className="bg-navy px-6 py-7 text-white sm:px-8">
          <div className="flex items-center gap-4">
            <span aria-hidden="true" style={{ backgroundColor: color }} className="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl text-2xl font-semibold ring-1 ring-white/25">{initials}</span>
            <div className="min-w-0">
              <p className="text-sm font-semibold text-blue-200">Buyer organization</p>
              <h2 className="mt-1 break-words text-3xl font-semibold tracking-[-0.02em]">{profile.business_name}</h2>
              <p className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-blue-100">
                <span className="flex items-center gap-1.5"><MapPin size={15} aria-hidden="true" /> {profile.district}</span>
                {hasDate(profile.created_at) && (
                  <span className="flex items-center gap-1.5"><CalendarDays size={15} aria-hidden="true" /> Member since {formatDate(profile.created_at)}</span>
                )}
              </p>
            </div>
          </div>
        </div>
        <div className="grid gap-3 border-b border-line bg-cloud/60 p-4 sm:grid-cols-2 sm:px-6 lg:grid-cols-4">
          <Stat icon={ScrollText} label="Open RFQs" value={openRfqs} to="/rfqs" />
          <Stat icon={ScrollText} label="Total RFQs" value={totalRfqs} to="/rfqs" />
          <Stat icon={Package} label="Manufacturing orders" value={orderCount} to="/orders" />
          <Stat icon={Heart} label="Shortlisted workshops" value={shortlistCount} to="/shortlist" />
        </div>
        <div className="grid gap-6 p-6 sm:p-8 lg:grid-cols-[minmax(0,1fr)_320px]">
          <div className="flex flex-col">
            <h3 className="text-base font-semibold text-navy">About</h3>
            <p className="mb-6 mt-3 max-w-3xl whitespace-pre-wrap leading-7 text-ink">{profile.description}</p>
            <div className="mt-auto flex flex-wrap gap-3 border-t border-line pt-6">
              <Link to="/rfqs/new" className="btn btn-primary"><FilePlus2 size={17} /> Create RFQ</Link>
              <Link to="/search" className="btn btn-secondary">Find workshops</Link>
            </div>
          </div>
          <aside className="flex flex-col rounded-xl border border-line bg-cloud/50 p-5">
            <h3 className="text-base font-semibold text-navy">Contact</h3>
            <dl className="mt-4 flex flex-1 flex-col justify-between gap-4 text-sm">
              <div><dt className="flex items-center gap-2 font-semibold text-navy"><ContactRound size={15} aria-hidden="true" /> Contact person</dt><dd className="mt-1 text-muted">{profile.contact_person}</dd></div>
              <div><dt className="flex items-center gap-2 font-semibold text-navy"><Mail size={15} aria-hidden="true" /> Contact details</dt><dd className="mt-1 break-words text-muted">{profile.contact_details}</dd></div>
              <div><dt className="flex items-center gap-2 font-semibold text-navy"><MapPin size={15} aria-hidden="true" /> District</dt><dd className="mt-1 text-muted">{profile.district}</dd></div>
              <div><dt className="flex items-center gap-2 font-semibold text-navy"><History size={15} aria-hidden="true" /> Last updated</dt><dd className="mt-1 text-muted">{formatDate(profile.updated_at)}</dd></div>
            </dl>
          </aside>
        </div>
      </section>
    </div>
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
          ? <ProfileView profile={profile} userId={user.id} />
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
