import { useEffect, useState } from 'react'
import { CircleAlert, LoaderCircle, RotateCcw } from 'lucide-react'
import { getAccountStatus, updateCurrentUser } from '../services/api.js'
import { useToast } from '../components/toast-context.js'

function formatDate(value) {
  if (!value) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(value))
}

export default function AccountStatusPage() {
  const [account, setAccount] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [reloadKey, setReloadKey] = useState(0)
  const [name, setName] = useState('')
  const [saving, setSaving] = useState(false)
  const notify = useToast()

  useEffect(() => {
    let cancelled = false
    getAccountStatus()
      .then((status) => {
        if (!cancelled) { setAccount(status); setName(status.name) }
      })
      .catch((loadError) => {
        if (!cancelled) setError(loadError.message || 'Could not load account status.')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [reloadKey])

  return (
    <section aria-labelledby="account-title" className="mx-auto w-full max-w-3xl">
      <p className="text-sm font-semibold text-muted">Account</p>
      <h1 id="account-title" className="mt-3 text-4xl font-semibold tracking-[-0.03em] text-navy">
        Account status
      </h1>
      <p className="mt-3 max-w-2xl leading-7 text-muted">
        Your registration details and current access status.
      </p>

      <div className="mt-8 min-h-72 rounded-2xl border border-line bg-white p-6 sm:p-8">
        {loading ? (
          <div className="flex min-h-56 items-center justify-center" role="status" aria-live="polite">
            <LoaderCircle className="h-6 w-6 animate-spin text-brand motion-reduce:animate-none" aria-hidden="true" />
            <span className="ml-3 font-medium text-muted">Loading account status</span>
          </div>
        ) : error ? (
          <div className="flex min-h-56 flex-col items-start justify-center">
            <CircleAlert className="h-7 w-7 text-red-700" aria-hidden="true" />
            <h2 className="mt-4 text-xl font-semibold text-navy">Account status unavailable</h2>
            <p className="mt-2 leading-7 text-muted" role="alert">{error}</p>
            <button
              type="button"
              className="btn btn-secondary mt-6"
              onClick={() => { setLoading(true); setError(''); setReloadKey((key) => key + 1) }}
            >
              <RotateCcw className="h-4 w-4" aria-hidden="true" />
              Try again
            </button>
          </div>
        ) : account && (
          <>
          <form className="mb-6 flex flex-wrap items-end gap-3 rounded-xl bg-cloud p-4" onSubmit={async (event) => { event.preventDefault(); setSaving(true); setError(''); try { const updated = await updateCurrentUser(name.trim()); setAccount((current) => ({ ...current, name: updated.name })); notify('Account name updated.') } catch (saveError) { setError(saveError.message || 'Could not update account.') } finally { setSaving(false) } }}>
            <label className="min-w-64 flex-1 text-sm font-semibold text-navy">Name
              <input value={name} onChange={(event) => setName(event.target.value)} required maxLength={120} disabled={saving} className="mt-2 h-11 w-full rounded-lg border border-line px-3 text-sm outline-none focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud" />
            </label>
            <button type="submit" disabled={saving || name.trim() === account.name} className="btn btn-primary">{saving ? 'Saving…' : 'Save name'}</button>
          </form>
          <dl className="divide-y divide-line">
            {[
              ['Name', account.name],
              ['Email', account.email],
              ['Role', account.role],
              ['Status', account.status],
              ['Registered', formatDate(account.created_at)],
            ].map(([label, value]) => (
              <div key={label} className="grid gap-1 py-4 first:pt-0 last:pb-0 sm:grid-cols-[180px_minmax(0,1fr)] sm:gap-6">
                <dt className="text-sm font-semibold text-muted">{label}</dt>
                <dd className="font-medium capitalize text-ink [overflow-wrap:anywhere]">{value}</dd>
              </div>
            ))}
          </dl>
          </>
        )}
      </div>
    </section>
  )
}
