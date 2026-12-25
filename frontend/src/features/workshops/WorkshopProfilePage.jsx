import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'
import { BadgeCheck, CalendarDays, Camera, ContactRound, Factory, Images, MapPin, Search, Send } from 'lucide-react'
import { RequestError, WorkspaceContent } from '../../components/WorkspaceContent.jsx'
import { useAuth } from '../../context/useAuth.js'
import { API_BASE_URL } from '../../services/api.js'
import { getPublicWorkshop } from './api.js'
import { useShortlist } from '../shortlist/useShortlist.js'
import { SaveWorkshop } from './WorkshopCard.jsx'
import { monogram } from '../../components/monogram.js'
import { WorkshopMap } from './WorkshopMap.jsx'

function hasDate(value) {
  return Boolean(value && !value.startsWith('0001-'))
}

function Stat({ label, value }) {
  return (
    <div className="rounded-xl border border-line bg-white px-4 py-3">
      <span className="block text-xl font-semibold text-navy">{value}</span>
      <span className="block text-sm text-muted">{label}</span>
    </div>
  )
}

function formatDate(value) {
  if (!value || value.startsWith('0001-')) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium' }).format(new Date(value))
}

export function WorkshopProfilePage() {
  const { id } = useParams()
  const { user } = useAuth()
  const shortlist = useShortlist()
  const profile = useQuery({
    queryKey: ['workshop-profile', id],
    queryFn: ({ signal }) => getPublicWorkshop(id, { auth: false, signal }),
  })
  const workshop = profile.data
  const capabilities = workshop?.capabilities || []
  const photos = workshop?.photos || []
  const mark = workshop ? monogram(workshop.name) : null
  const operatingAreas = workshop?.operating_locations?.split(',').filter((area) => area.trim()).length || 0
  const contactParts = (workshop?.contact_details || '').split(/[·,]/).map((part) => part.trim()).filter(Boolean)

  return (
    <WorkspaceContent title="Workshop profile" description="Verified supplier details, capabilities, and previous work.">
      <RequestError error={profile.error || shortlist.list.error || shortlist.change.error} />
      {profile.isPending && <p role="status" className="text-muted">Loading workshop…</p>}
      {workshop && (
        <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_320px]">
          <div className="space-y-5">
            <section aria-label="Workshop overview" className="overflow-hidden rounded-2xl border border-line bg-white">
              <div className="bg-navy px-6 py-7 text-white sm:px-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="flex min-w-0 items-center gap-4">
                    <span aria-hidden="true" style={{ backgroundColor: mark.color }} className="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl text-2xl font-semibold ring-1 ring-white/25">{mark.initials}</span>
                    <div className="min-w-0">
                      <p className="text-sm font-semibold text-blue-200">Verified manufacturer</p>
                      <h2 className="mt-1 break-words text-3xl font-semibold tracking-[-0.02em]">{workshop.name}</h2>
                      <p className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-blue-100">
                        <span className="flex items-center gap-1.5"><MapPin size={15} aria-hidden="true" /> {[workshop.district, workshop.division].filter(Boolean).join(', ') || 'Location not specified'}</span>
                        {hasDate(workshop.created_at) && <span className="flex items-center gap-1.5"><CalendarDays size={15} aria-hidden="true" /> Member since {formatDate(workshop.created_at)}</span>}
                      </p>
                    </div>
                  </div>
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-green-50 px-3 py-1.5 text-xs font-semibold text-green-800 ring-1 ring-inset ring-green-200">
                    <BadgeCheck size={15} /> Admin verified
                  </span>
                </div>
              </div>
              <div className="grid gap-3 border-b border-line bg-cloud/60 p-4 sm:grid-cols-2 sm:px-6 lg:grid-cols-4">
                <Stat label="Status" value="Approved" />
                <Stat label="Capabilities" value={capabilities.length} />
                <Stat label="Previous work" value={photos.length ? `${photos.length} photos` : 'None yet'} />
                <Stat label="Operating areas" value={operatingAreas || '—'} />
              </div>
              <div className="p-6 sm:p-8">
                <h3 className="text-base font-semibold text-navy">About this workshop</h3>
                <p className="mt-3 max-w-3xl whitespace-pre-wrap leading-7 text-ink">{workshop.description || 'This workshop has not added a description yet.'}</p>
              </div>
            </section>

            <WorkshopMap latitude={workshop.latitude} longitude={workshop.longitude}
              name={workshop.name} address={workshop.address}
              district={workshop.district} division={workshop.division} />

            <section aria-label="Capabilities" className="rounded-2xl border border-line bg-white p-6">
              <h3 className="text-xl font-semibold text-navy">Capabilities</h3>
              <p className="mt-1 text-sm text-muted">Processes, materials, equipment, and production limits recorded by the workshop.</p>
              {capabilities.length ? (
                <div className="mt-5 overflow-x-auto rounded-xl border border-line">
                  <table className="w-full min-w-[760px] text-left text-sm">
                    <thead className="bg-cloud text-navy"><tr>
                      <th className="px-4 py-3 font-semibold">Process</th><th className="px-4 py-3 font-semibold">Material</th>
                      <th className="px-4 py-3 font-semibold">Machine</th><th className="px-4 py-3 font-semibold">Dimensions</th>
                      <th className="px-4 py-3 font-semibold">MOQ</th><th className="px-4 py-3 font-semibold">Lead time</th>
                    </tr></thead>
                    <tbody className="divide-y divide-line">
                      {capabilities.map((item) => (
                        <tr key={item.id}>
                          <td className="px-4 py-3 font-medium text-navy">{item.process}</td>
                          <td className="px-4 py-3">{item.material}</td>
                          <td className="px-4 py-3">{item.machine_type || 'Not specified'}</td>
                          <td className="px-4 py-3">{[item.min_dimension, item.max_dimension].filter(Boolean).join(' to ') || 'Not specified'}</td>
                          <td className="px-4 py-3">{item.moq || 'Not specified'}</td>
                          <td className="px-4 py-3">{item.lead_time_days ? `${item.lead_time_days} days` : 'Not specified'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              ) : <p className="mt-4 text-sm text-muted">No capabilities published yet. Buyers cannot match RFQs to this workshop until capabilities are added.</p>}
            </section>

            <section aria-label="Previous work" className="rounded-2xl border border-line bg-white p-6">
              <div className="flex items-center gap-3">
                <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-cloud text-brand"><Images aria-hidden="true" /></span>
                <div><h3 className="text-xl font-semibold text-navy">Previous work</h3><p className="text-sm text-muted">Photos supplied by the workshop and reviewed during verification.</p></div>
              </div>
              {photos.length ? (
                <div className="mt-5 grid gap-4 sm:grid-cols-2">
                  {photos.map((photo) => (
                    <figure key={photo.id} className="overflow-hidden rounded-xl border border-line bg-white">
                      <img className="aspect-[4/3] w-full object-cover" src={`${API_BASE_URL}/api/workshops/${workshop.id}/photos/${photo.id}/content`} alt={photo.caption || 'Previous workshop project'} loading="lazy" />
                      <figcaption className="flex items-center gap-2 p-3 text-sm text-muted"><Camera size={15} /> {photo.caption || 'Previous workshop project'}</figcaption>
                    </figure>
                  ))}
                </div>
              ) : <p className="mt-4 text-sm text-muted">No previous-work photos published yet.</p>}
            </section>
          </div>

          <aside className="flex flex-col gap-5 xl:sticky xl:top-6">
            <section aria-label="Buyer actions" className="rounded-2xl border border-line bg-white p-5">
              <h3 className="font-semibold text-navy">Work with this workshop</h3>
              <p className="mt-2 text-sm leading-6 text-muted">Save it for later, or invite it from one of your open RFQs.</p>
              <div className="mt-4 space-y-3">
                <SaveWorkshop workshop={workshop} shortlist={shortlist} className="w-full" />
                {user?.role === 'buyer' && <Link className="btn btn-primary w-full" to="/rfqs"><Send size={17} /> Invite from an RFQ</Link>}
                <Link className="btn btn-secondary w-full" to="/search"><Search size={17} /> Find similar workshops</Link>
              </div>
            </section>
            <section aria-label="Workshop contact" className="flex flex-1 flex-col rounded-2xl border border-line bg-white p-5">
              <h3 className="font-semibold text-navy">Contact and location</h3>
              <dl className="mt-4 flex flex-1 flex-col justify-between gap-4 text-sm">
                <div><dt className="flex items-center gap-2 font-semibold text-navy"><MapPin size={15} className="text-brand" /> Address</dt><dd className="mt-1 leading-6 text-muted">{workshop.address}</dd></div>
                <div><dt className="flex items-center gap-2 font-semibold text-navy"><Factory size={15} className="text-brand" /> Operating areas</dt><dd className="mt-1 leading-6 text-muted">{workshop.operating_locations || 'Not specified'}</dd></div>
                <div><dt className="flex items-center gap-2 font-semibold text-navy"><ContactRound size={15} className="text-brand" /> Contact</dt><dd className="mt-1 leading-6 text-muted">{contactParts.length ? contactParts.map((part) => <span key={part} className="block break-words">{part}</span>) : 'Not specified'}</dd></div>
                <div><dt className="flex items-center gap-2 font-semibold text-navy"><CalendarDays size={15} className="text-brand" /> Profile updated</dt><dd className="mt-1 text-muted">{formatDate(workshop.updated_at)}</dd></div>
              </dl>
            </section>
          </aside>
        </div>
      )}
    </WorkspaceContent>
  )
}

