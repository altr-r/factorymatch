import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, Factory, LoaderCircle } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router'
import { useAuth } from '../../context/useAuth.js'
import { useToast } from '../../components/toast-context.js'
import { roleHomePath, roleOnboardingPath, routeAllowsRole } from '../../routes/registry.js'

const inputClassName = 'mt-2 h-12 w-full rounded-lg border border-line bg-white px-3.5 text-base outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:shadow-[0_0_0_3px_rgb(37_99_235/0.16)] disabled:cursor-not-allowed disabled:bg-cloud disabled:text-muted'

function destinationFor(user, intendedPath) {
  if (
    intendedPath
    && intendedPath !== '/login'
    && intendedPath !== '/register'
    && routeAllowsRole(intendedPath.split('?')[0], user.role)
  ) {
    return intendedPath
  }
  return roleHomePath(user.role)
}

export default function AuthPage({ route }) {
  const isRegister = route.id === 'register'
  const { user, loading, login, register } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const notify = useToast()
  const intendedPath = location.state?.from
  const [name, setName] = useState('')
  const [role, setRole] = useState('buyer')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const errorRef = useRef(null)

  useEffect(() => {
    if (!loading && user) {
      navigate(destinationFor(user, intendedPath), { replace: true })
    }
  }, [loading, user, intendedPath, navigate])

  useEffect(() => {
    if (error) errorRef.current?.focus()
  }, [error])

  async function handleSubmit(event) {
    event.preventDefault()
    setError('')
    setSubmitting(true)
    try {
      const signedInUser = isRegister
        ? await register({ name: name.trim(), email: email.trim(), password, role })
        : await login(email.trim(), password)
      notify(isRegister ? 'Account created.' : 'Signed in.')
      navigate(isRegister ? roleOnboardingPath(signedInUser.role) : destinationFor(signedInUser, intendedPath), { replace: true })
    } catch (submitError) {
      setError(submitError.message || 'Could not complete sign-in. Try again.')
    } finally {
      setSubmitting(false)
    }
  }

  const switchPath = isRegister ? '/login' : '/register'

  return (
    <div className="min-h-svh bg-cloud">
      <a className="skip-link" href="#main-content">Skip to content</a>
      <header className="border-b border-line bg-white">
        <div className="wrap flex h-[72px] items-center justify-between">
          <Link to="/" className="nav-link flex min-h-11 items-center gap-2.5 rounded-lg font-bold text-navy">
            <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-navy text-white">
              <Factory className="h-5 w-5" aria-hidden="true" />
            </span>
            FactoryMatch
          </Link>
          <Link to="/" className="text-link">
            <ArrowLeft className="h-4 w-4" aria-hidden="true" />
            Back home
          </Link>
        </div>
      </header>

      <main id="main-content" className="wrap grid items-center gap-10 py-12 lg:min-h-[calc(100svh-72px)] lg:grid-cols-[0.9fr_1.1fr] lg:py-16">
        <section aria-labelledby="auth-title">
          <h1 id="auth-title" className="mt-5 max-w-[11ch] text-5xl font-semibold leading-[1.02] tracking-[-0.04em] text-navy sm:text-6xl">
            {isRegister ? 'Create your FactoryMatch account' : 'Sign in to FactoryMatch'}
          </h1>
          <p className="mt-5 max-w-xl text-lg leading-8 text-muted">{route.description}</p>
        </section>

        <section aria-label={`${route.label} form`} className="rounded-2xl border border-line bg-white p-6 shadow-[0_18px_50px_rgb(20_45_78/0.08)] sm:p-8">
          <form className="space-y-5" onSubmit={handleSubmit} aria-busy={submitting}>
            {isRegister && (
              <>
                <div>
                  <label htmlFor="name" className="text-sm font-semibold text-navy">Full name</label>
                  <input
                    id="name"
                    name="name"
                    autoComplete="name"
                    required
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                    disabled={submitting}
                    className={inputClassName}
                  />
                </div>
                <fieldset>
                  <legend className="text-sm font-semibold text-navy">Account type</legend>
                  <div className="mt-2 grid grid-cols-2 gap-3">
                    {['buyer', 'manufacturer'].map((accountRole) => (
                      <label key={accountRole} className="auth-choice flex min-h-12 cursor-pointer items-center gap-2 rounded-lg border border-line px-3.5 font-medium capitalize has-[:checked]:border-brand has-[:checked]:bg-blue-50 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-brand has-[:focus-visible]:outline-offset-2">
                        <input
                          type="radio"
                          name="role"
                          value={accountRole}
                          checked={role === accountRole}
                          onChange={() => setRole(accountRole)}
                          disabled={submitting}
                          className="h-4 w-4 accent-[#2563eb]"
                        />
                        {accountRole}
                      </label>
                    ))}
                  </div>
                </fieldset>
              </>
            )}
            <div>
              <label htmlFor="email" className="text-sm font-semibold text-navy">Email</label>
              <input
                id="email"
                name="email"
                type="email"
                autoComplete="email"
                required
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                disabled={submitting}
                className={inputClassName}
              />
            </div>
            <div>
              <label htmlFor="password" className="text-sm font-semibold text-navy">Password</label>
              <input
                id="password"
                name="password"
                type="password"
                autoComplete={isRegister ? 'new-password' : 'current-password'}
                required
                minLength={isRegister ? 8 : undefined}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                disabled={submitting}
                aria-describedby={isRegister ? 'password-hint' : undefined}
                className={inputClassName}
              />
              {isRegister && <p id="password-hint" className="mt-2 text-sm text-muted">Use at least 8 characters with a letter and a number.</p>}
            </div>

            <div className="flex min-h-11 items-center" aria-live="polite">
              {error && (
                <p
                  ref={errorRef}
                  tabIndex={-1}
                  role="alert"
                  className="w-full rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm font-medium leading-6 text-red-800 outline-none"
                >
                  {error}
                </p>
              )}
            </div>

            {!isRegister && <p className="text-right text-sm"><Link to="/forgot-password" className="font-semibold text-brand-dark underline underline-offset-4">Forgot password?</Link></p>}
            <button type="submit" disabled={submitting || loading} className="btn btn-primary w-full">
              {submitting && (
                <LoaderCircle className="h-5 w-5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
              )}
              {submitting
                ? (isRegister ? 'Creating account' : 'Signing in')
                : (isRegister ? 'Create account' : 'Sign in')}
            </button>
          </form>
          <p className="mt-6 text-center text-[15px] text-muted">
            {isRegister ? 'Already have an account? ' : 'New to FactoryMatch? '}
            <Link
              to={switchPath}
              state={intendedPath ? { from: intendedPath } : undefined}
              className="font-semibold text-brand-dark underline underline-offset-4"
            >
              {isRegister ? 'Sign in' : 'Create account'}
            </Link>
          </p>
        </section>
      </main>
    </div>
  )
}
