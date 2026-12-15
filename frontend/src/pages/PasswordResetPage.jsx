import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { ArrowLeft, Factory, LoaderCircle } from 'lucide-react'
import { forgotPassword, resetPassword } from '../services/api.js'
import { useToast } from '../components/toast-context.js'

const inputClassName = 'mt-2 h-12 w-full rounded-lg border border-line bg-white px-3.5 text-base outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:shadow-[0_0_0_3px_rgb(37_99_235/0.16)] disabled:bg-cloud'

export default function PasswordResetPage({ mode }) {
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const notify = useToast()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const isReset = mode === 'reset'
  async function submit(event) {
    event.preventDefault(); setError(''); setNotice(''); setSubmitting(true)
    try {
      if (isReset) {
        await resetPassword(params.get('token') || '', password)
        notify('Password reset. Sign in with your new password.')
        navigate('/login', { replace: true })
      } else {
        const result = await forgotPassword(email.trim())
        setNotice(result.status)
      }
    } catch (submitError) { setError(submitError.message || 'Could not complete password reset.') }
    finally { setSubmitting(false) }
  }
  return (
    <div className="min-h-svh bg-cloud">
      <header className="border-b border-line bg-white"><div className="wrap flex h-[72px] items-center justify-between">
        <Link to="/" className="flex min-h-11 items-center gap-2.5 font-bold text-navy"><span className="flex h-10 w-10 items-center justify-center rounded-lg bg-navy text-white"><Factory className="h-5 w-5" /></span>FactoryMatch</Link>
        <Link to="/login" className="text-link"><ArrowLeft className="h-4 w-4" /> Back to sign in</Link>
      </div></header>
      <main className="wrap grid items-center gap-10 py-12 lg:min-h-[calc(100svh-72px)] lg:grid-cols-[0.9fr_1.1fr]">
        <section><h1 className="max-w-[11ch] text-5xl font-semibold leading-[1.02] tracking-[-0.04em] text-navy sm:text-6xl">{isReset ? 'Set a new password' : 'Get a reset link'}</h1>
        <p className="mt-5 max-w-xl text-lg leading-8 text-muted">{isReset ? 'This link works once and expires 30 minutes after it was sent.' : 'Use the email on your FactoryMatch account. We will not confirm whether that address is registered.'}</p></section>
        <section className="rounded-2xl border border-line bg-white p-6 shadow-[0_18px_50px_rgb(20_45_78/0.08)] sm:p-8">
          <p className="mb-6 border-b border-line pb-4 text-sm font-semibold text-navy">{isReset ? 'Password reset' : 'Account recovery'}</p>
          <form className="space-y-5" onSubmit={submit}>
            {isReset ? <div><label htmlFor="password" className="text-sm font-semibold text-navy">New password</label>
              <input id="password" type="password" required minLength={8} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} disabled={submitting} className={inputClassName} />
              <p className="mt-2 text-sm text-muted">Use at least 8 characters with a letter and a number.</p></div>
            : <div><label htmlFor="email" className="text-sm font-semibold text-navy">Email</label>
              <input id="email" type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} disabled={submitting} className={inputClassName} /></div>}
            {error && <p role="alert" className="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm font-medium text-red-800">{error}</p>}
            {notice && <p role="status" className="rounded-lg bg-green-50 px-3.5 py-2.5 text-sm font-medium text-green-800">{notice}</p>}
            <button type="submit" disabled={submitting} className="btn btn-primary w-full">{submitting && <LoaderCircle className="h-5 w-5 animate-spin" />}{submitting ? 'Working…' : isReset ? 'Reset password' : 'Send reset link'}</button>
          </form>
        </section>
      </main>
    </div>
  )
}
