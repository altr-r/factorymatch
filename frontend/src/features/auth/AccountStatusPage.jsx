import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import {
  ArrowRight,
  Building2,
  BadgeCheck,
  CalendarDays,
  CircleAlert,
  ContactRound,
  KeyRound,
  Mail,
  Pencil,
  RotateCcw,
  Save,
  ShieldCheck,
  Wrench,
} from 'lucide-react'
import { forgotPassword, getAccountStatus, updateCurrentUser } from './api.js'
import { useAuth } from '../../context/useAuth.js'
import { useToast } from '../../components/toast-context.js'
import { WorkspaceContent } from '../../components/WorkspaceContent.jsx'

const roleLabels = {
  buyer: 'Buyer',
  manufacturer: 'Manufacturer',
  admin: 'Admin',
}

const statusStyles = {
  active: 'bg-green-50 text-green-800 ring-green-600/20',
  pending: 'bg-amber-50 text-amber-800 ring-amber-600/25',
  suspended: 'bg-red-50 text-red-800 ring-red-600/20',
}

const statusDots = {
  active: 'bg-green-600',
  pending: 'bg-amber-500',
  suspended: 'bg-red-600',
}

function accessSummary(account) {
  if (account.status === 'pending') {
    return 'Your account is waiting for approval. Workspace access opens once an admin activates it.'
  }
  if (account.status === 'suspended') {
    return 'Your access is suspended. Contact an admin if you believe this is a mistake.'
  }
  if (account.role === 'buyer') {
    return 'You can post RFQs, compare quotations, and award suppliers.'
  }
  if (account.role === 'manufacturer') {
    return 'You can receive RFQ invitations, submit quotations, and manage production.'
  }
  return 'You can review verification requests and manage user access.'
}

function initials(name) {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join('') || '?'
}

function formatDate(value) {
  if (!value || value.startsWith('0001-')) return 'Not recorded'
  return new Intl.DateTimeFormat('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(value))
}

function StatusPill({ status }) {
  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${statusStyles[status] || 'bg-cloud text-muted ring-line'}`}>
      <span className={`h-1.5 w-1.5 rounded-full ${statusDots[status] || 'bg-muted'}`} aria-hidden="true" />
      {status}
    </span>
  )
}

function IdentityHeader({ account }) {
  return (
    <section aria-label="Account identity" className="overflow-hidden rounded-2xl border border-line bg-white">
      <div className="flex flex-wrap items-center gap-5 bg-navy px-6 py-7 text-white sm:px-8">
        <span className="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl bg-white/10 text-xl font-semibold ring-1 ring-inset ring-white/20" aria-hidden="true">
          {initials(account.name)}
        </span>
        <div className="min-w-0 flex-1">
          <h2 className="break-words text-3xl font-semibold tracking-[-0.02em]">{account.name}</h2>
          <p className="mt-1.5 break-all text-sm text-blue-100">{account.email.toLowerCase()}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <span className="inline-flex items-center rounded-full bg-white/10 px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ring-white/20">
            {roleLabels[account.role] || account.role}
          </span>
          <StatusPill status={account.status} />
        </div>
      </div>
      <p className="flex items-start gap-2.5 px-6 py-4 text-sm leading-6 text-muted sm:px-8">
        <ShieldCheck className="mt-0.5 h-5 w-5 shrink-0 text-teal" aria-hidden="true" />
        {accessSummary(account)}
      </p>
    </section>
  )
}

function ProfileLinkCard({ account }) {
  const card = {
    buyer: {
      icon: Building2,
      title: 'Organization profile',
      description: 'The business profile manufacturers see when you invite them to quote. Separate from your account status.',
      to: '/buyer-profile',
      action: 'Open organization profile',
    },
    manufacturer: {
      icon: Wrench,
      title: 'Workshop profile',
      description: 'The workshop profile buyers see in search and on invitations. Separate from your account status.',
      to: '/my-workshop',
      action: 'Open workshop profile',
    },
    admin: {
      icon: ShieldCheck,
      title: 'Verification queue',
      description: 'Review manufacturer verification requests and manage who can participate.',
      to: '/admin/verification',
      action: 'Open verification queue',
    },
  }[account.role]
  if (!card) return null
  const Icon = card.icon
  return (
    <Link
      to={card.to}
      className="linked-card group flex flex-1 flex-col rounded-2xl border border-line bg-white p-6"
    >
      <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-cloud text-brand">
        <Icon aria-hidden="true" />
      </span>
      <h2 className="mt-4 text-xl font-semibold text-navy">{card.title}</h2>
      <p className="mb-4 mt-1.5 text-sm leading-6 text-muted">{card.description}</p>
      <span className="mt-auto inline-flex items-center gap-1.5 text-sm font-semibold text-brand-dark">
        {card.action}
        <ArrowRight className="h-4 w-4 transition-transform duration-150 group-hover:translate-x-0.5" aria-hidden="true" />
      </span>
    </Link>
  )
}

export default function AccountStatusPage() {
  const { updateUserName } = useAuth()
  const notify = useToast()
  const [account, setAccount] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [reloadKey, setReloadKey] = useState(0)
  const [name, setName] = useState('')
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [resetState, setResetState] = useState('idle')
  const [editingName, setEditingName] = useState(false)

  useEffect(() => {
    let cancelled = false
    getAccountStatus()
      .then((status) => {
        if (!cancelled) { setAccount(status); setName(status.name) }
      })
      .catch((loadError) => {
        if (!cancelled) setError(loadError.message || 'Could not load your account.')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [reloadKey])

  async function saveName(event) {
    event.preventDefault()
    setSaving(true)
    setSaveError('')
    try {
      const updated = await updateCurrentUser(name.trim())
      setAccount((current) => ({ ...current, name: updated.name }))
      setName(updated.name)
      setEditingName(false)
      updateUserName?.(updated.name)
      notify('Account name updated.')
    } catch (saveFailure) {
      setSaveError(saveFailure.message || 'Could not update your name.')
    } finally {
      setSaving(false)
    }
  }

  async function sendResetLink() {
    setResetState('sending')
    try {
      await forgotPassword(account.email)
      setResetState('sent')
    } catch {
      setResetState('failed')
    }
  }

  const nameChanged = Boolean(account && name.trim() !== account.name)

  function cancelNameEdit() {
    setName(account.name)
    setSaveError('')
    setEditingName(false)
  }

  return (
    <WorkspaceContent
      title="Account"
      description="Your sign-in identity and current access status."
    >
      {loading ? (
        <div role="status" aria-label="Loading account" className="space-y-5">
          <div className="h-44 animate-pulse rounded-2xl bg-white" />
          <div className="grid gap-5 lg:grid-cols-2">
            <div className="h-72 animate-pulse rounded-2xl bg-white" />
            <div className="h-72 animate-pulse rounded-2xl bg-white" />
          </div>
        </div>
      ) : error ? (
        <div className="rounded-2xl border border-line bg-white p-6 sm:p-8">
          <CircleAlert className="h-7 w-7 text-red-700" aria-hidden="true" />
          <h2 className="mt-4 text-xl font-semibold text-navy">Account unavailable</h2>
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
        <div className="space-y-5">
          <IdentityHeader account={account} />

          <div className="grid gap-5 lg:grid-cols-2">
            <section aria-labelledby="account-details-title" className="flex flex-col rounded-2xl border border-line bg-white p-6">
              <div className="flex items-center justify-between gap-4">
                <h2 id="account-details-title" className="text-xl font-semibold text-navy">Account details</h2>
                {!editingName && (
                  <button
                    type="button"
                    onClick={() => { setName(account.name); setSaveError(''); setEditingName(true) }}
                    aria-label="Edit name"
                    title="Edit name"
                    className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-muted transition-[background-color,color,transform] duration-150 hover:bg-cloud hover:text-navy focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/30 active:scale-[0.97]"
                  >
                    <Pencil size={16} aria-hidden="true" />
                  </button>
                )}
              </div>
              <form onSubmit={saveName} className="mt-5 border-t border-line">
                <div className="flex min-h-[76px] items-center justify-between gap-6 py-4">
                  <span className="flex shrink-0 items-center gap-2 text-sm font-semibold text-muted"><ContactRound size={16} aria-hidden="true" /> Name</span>
                  {editingName ? (
                    <div className="flex min-w-0 flex-1 items-center justify-end gap-2">
                      <input
                        id="account-name"
                        aria-label="Name"
                        value={name}
                        onChange={(event) => setName(event.target.value)}
                        onKeyDown={(event) => { if (event.key === 'Escape' && !saving) cancelNameEdit() }}
                        required
                        maxLength={120}
                        disabled={saving}
                        autoComplete="name"
                        autoFocus
                        className="h-11 min-w-0 flex-1 rounded-lg border border-line bg-white px-3 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20 disabled:bg-cloud"
                      />
                      <button
                        type="button"
                        onClick={cancelNameEdit}
                        disabled={saving}
                        className="btn btn-secondary shrink-0"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        disabled={saving || !name.trim() || !nameChanged}
                        className="btn btn-primary shrink-0"
                      >
                        <Save size={17} aria-hidden="true" />
                        {saving ? 'Saving…' : 'Save'}
                      </button>
                    </div>
                  ) : (
                    <span className="break-words text-right text-sm font-medium text-ink">{account.name}</span>
                  )}
                </div>
                {saveError && (
                  <p role="alert" className="mb-4 rounded-lg bg-red-50 p-3 text-sm text-red-800">{saveError}</p>
                )}
              </form>

              <dl className="flex flex-1 flex-col divide-y divide-line border-t border-line">
                <div className="flex flex-1 items-center justify-between gap-6 py-4">
                  <dt className="flex items-center gap-2 text-sm font-semibold text-muted">
                    <Mail size={16} aria-hidden="true" /> Email
                  </dt>
                  <dd className="break-all text-right text-sm font-medium text-ink">{account.email.toLowerCase()}</dd>
                </div>
                <div className="flex flex-1 items-center justify-between gap-6 py-4">
                  <dt className="flex items-center gap-2 text-sm font-semibold text-muted"><ShieldCheck size={16} aria-hidden="true" /> Role</dt>
                  <dd className="text-sm font-medium text-ink">{roleLabels[account.role] || account.role}</dd>
                </div>
                <div className="flex flex-1 items-center justify-between gap-6 py-4">
                  <dt className="flex items-center gap-2 text-sm font-semibold text-muted"><BadgeCheck size={16} aria-hidden="true" /> Status</dt>
                  <dd><StatusPill status={account.status} /></dd>
                </div>
                <div className="flex flex-1 items-center justify-between gap-6 py-4">
                  <dt className="flex items-center gap-2 text-sm font-semibold text-muted">
                    <CalendarDays size={16} aria-hidden="true" /> Registered
                  </dt>
                  <dd className="text-sm font-medium text-ink">{formatDate(account.created_at)}</dd>
                </div>
              </dl>
            </section>

            <div className="flex flex-col gap-5">
              <ProfileLinkCard account={account} />

              <section aria-labelledby="account-security-title" className="flex flex-1 flex-col rounded-2xl border border-line bg-white p-6">
                <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-cloud text-brand">
                  <KeyRound aria-hidden="true" />
                </span>
                <h2 id="account-security-title" className="mt-4 text-xl font-semibold text-navy">Password</h2>
                <p className="mb-4 mt-1.5 text-sm leading-6 text-muted">
                  We will email a reset link to {account.email.toLowerCase()}. Resetting your password signs out your other sessions.
                </p>
                {resetState === 'sent' && (
                  <p role="status" className="mb-4 rounded-lg bg-green-50 p-3 text-sm font-medium text-green-800">
                    Reset link sent. Check your inbox.
                  </p>
                )}
                {resetState === 'failed' && (
                  <p role="alert" className="mb-4 rounded-lg bg-red-50 p-3 text-sm text-red-800">
                    Could not send the reset link. Try again in a moment.
                  </p>
                )}
                <button
                  type="button"
                  onClick={sendResetLink}
                  disabled={resetState === 'sending'}
                  className="btn btn-secondary mt-auto self-start"
                >
                  <Mail size={17} aria-hidden="true" />
                  {resetState === 'sending' ? 'Sending…' : resetState === 'sent' ? 'Send reset link again' : 'Email me a reset link'}
                </button>
              </section>
            </div>
          </div>
        </div>
      )}
    </WorkspaceContent>
  )
}
