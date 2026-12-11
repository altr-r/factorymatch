import { ArrowLeft, Factory } from 'lucide-react'
import { Link } from 'react-router'
import { StatusPill } from '../components/PageShell.jsx'

export default function AuthPage({ route }) {
  const isRegister = route.id === 'register'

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
          <div className="flex flex-wrap items-center gap-3 text-sm font-semibold text-muted">
            <span>{route.feature}</span>
            <StatusPill status={route.status} />
          </div>
          <h1 id="auth-title" className="mt-5 max-w-[11ch] text-5xl font-semibold leading-[1.02] tracking-[-0.04em] text-navy sm:text-6xl">
            {isRegister ? 'Create your FactoryMatch account' : 'Sign in to FactoryMatch'}
          </h1>
          <p className="mt-5 max-w-xl text-lg leading-8 text-muted">{route.description}</p>
          <p className="mt-6 max-w-xl leading-7 text-muted">
            Next step: {route.nextStep}
          </p>
        </section>

        <section aria-label={`${route.label} form shell`} className="rounded-2xl border border-line bg-white p-6 shadow-[0_18px_50px_rgb(20_45_78/0.08)] sm:p-8">
          <form className="space-y-5" onSubmit={(event) => event.preventDefault()}>
            {isRegister && (
              <>
                <div>
                  <label htmlFor="name" className="text-sm font-semibold text-navy">Full name</label>
                  <input id="name" name="name" autoComplete="name" className="mt-2 h-12 w-full rounded-lg border border-line bg-white px-3.5 text-base outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:shadow-[0_0_0_3px_rgb(37_99_235/0.16)]" />
                </div>
                <fieldset>
                  <legend className="text-sm font-semibold text-navy">Account type</legend>
                  <div className="mt-2 grid grid-cols-2 gap-3">
                    {['Buyer', 'Manufacturer'].map((role, index) => (
                      <label key={role} className="flex min-h-12 cursor-pointer items-center gap-2 rounded-lg border border-line px-3.5 font-medium has-[:checked]:border-brand has-[:checked]:bg-blue-50">
                        <input type="radio" name="role" value={role.toLowerCase()} defaultChecked={index === 0} className="h-4 w-4 accent-[#2563eb]" />
                        {role}
                      </label>
                    ))}
                  </div>
                </fieldset>
              </>
            )}
            <div>
              <label htmlFor="email" className="text-sm font-semibold text-navy">Email</label>
              <input id="email" name="email" type="email" autoComplete="email" className="mt-2 h-12 w-full rounded-lg border border-line bg-white px-3.5 text-base outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:shadow-[0_0_0_3px_rgb(37_99_235/0.16)]" />
            </div>
            <div>
              <label htmlFor="password" className="text-sm font-semibold text-navy">Password</label>
              <input id="password" name="password" type="password" autoComplete={isRegister ? 'new-password' : 'current-password'} className="mt-2 h-12 w-full rounded-lg border border-line bg-white px-3.5 text-base outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:shadow-[0_0_0_3px_rgb(37_99_235/0.16)]" />
              {isRegister && <p className="mt-2 text-sm text-muted">Use at least 8 characters with a letter and a number.</p>}
            </div>
            <button type="submit" aria-disabled="true" className="btn btn-primary w-full">
              {isRegister ? 'Create account' : 'Sign in'}
            </button>
          </form>
          <p className="mt-6 text-center text-[15px] text-muted">
            {isRegister ? 'Already have an account? ' : 'New to FactoryMatch? '}
            <Link to={isRegister ? '/login' : '/register'} className="font-semibold text-brand-dark underline underline-offset-4">
              {isRegister ? 'Sign in' : 'Create account'}
            </Link>
          </p>
        </section>
      </main>
    </div>
  )
}
