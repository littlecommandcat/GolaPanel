import { useEffect, useState } from 'react'
import Header from './Header'
import Dashboard from './pages/Dashboard'
import StatusPage from './pages/StatusPage'
import type { Bots, Suspension, User } from './types'

type Health = 'checking' | 'online' | 'offline'

const healthLabels: Record<Health, string> = {
  checking: 'Checking server',
  online: 'Server online',
  offline: 'Server offline',
}

const loginErrors: Record<string, string> = {
  access_denied: 'Discord login was cancelled.',
  invalid_state: 'Your login session expired. Please try again.',
}

async function fetchHealth(): Promise<Health> {
  try {
    const res = await fetch('/api/health')
    if (!res.ok) return 'offline'
    const body: { status: string } = await res.json()
    return body.status === 'ok' ? 'online' : 'offline'
  } catch {
    return 'offline'
  }
}

async function fetchUser(): Promise<User | null> {
  try {
    const res = await fetch('/api/auth/me')
    return res.ok ? await res.json() : null
  } catch {
    return null
  }
}


// Dash API
async function fetchBots(): Promise<Bots | []> {
  try {
    const res = await fetch('/api/dash/bots')
    return res.ok ? await res.json() : []
  } catch {
    return []
  }
}

async function fetchSuspensions(): Promise<Suspension[] | null> {
  try {
    const res = await fetch('/api/dash/suspensions')
    return res.ok ? await res.json() : null
  } catch {
    return null
  }
}

async function requestLogout(): Promise<boolean> {
  try {
    const res = await fetch('/api/auth/logout', { method: 'POST' })
    return res.ok
  } catch {
    return false
  }
}

export default function App() {
  const [health, setHealth] = useState<Health>('checking')
  const [user, setUser] = useState<User | null>(null)
  const [bots, setBots] = useState<Bots>([])
  const [suspensions, setSuspensions] = useState<Suspension[] | null>()
  const [loading, setLoading] = useState(true)
  const error = new URLSearchParams(window.location.search).get('error')

  const onDashboard = window.location.pathname === '/dashboard'
  const path = !user ? '/' : user.is_admin && onDashboard ? '/dashboard' : '/status'

  useEffect(() => {
    let active = true
    fetchHealth().then((result) => {
      if (active) setHealth(result)
    })
    fetchUser().then((result) => {
      if (!active) return
      setUser(result)
      setLoading(false)
    })
    if (onDashboard) {
      fetchBots().then((result) => {
        if (active) setBots(result)
      })
      fetchSuspensions().then((result) => {
        if (active) setSuspensions(result)
      })
    }
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    if (loading) return
    if (window.location.pathname !== path) window.history.replaceState(null, '', path)
  }, [loading, path])

  async function refresh() {
    const [nextBots, nextSuspensions] = await Promise.all([fetchBots(), fetchSuspensions()])
    setBots(nextBots)
    setSuspensions(nextSuspensions)
  }

  async function logout() {
    const ok = await requestLogout()
    if (ok) {
      setUser(null)
      setBots([])
      setSuspensions(undefined)
    }
    return ok
  }

  if (user) {
    return (
      <>
        <Header user={user} path={path} onLogout={logout} />
        {path === '/dashboard' ? (
          <Dashboard bots={bots} suspensions={suspensions} onChange={refresh} />
        ) : (
          <StatusPage />
        )}
      </>
    )
  }

  return (
    <main className="page">
      <section className="card" aria-busy={loading}>
        <h1>
          <a href="/" className="no-link-style">GolaPanel</a>
        </h1>
        {loading ? (
          <p className="muted">Loading...</p>
        ) : (
          <>
            <p className="muted">Sign in to continue</p>
            {error && (
              <p className="error" role="alert">
                {loginErrors[error] ?? 'Login failed. Please try again.'}
              </p>
            )}
            <a className="button" href="/api/auth/discord/login">
              Login with Discord
            </a>
          </>
        )}
      </section>
      <p className={`health ${health}`} role="status">
        {healthLabels[health]}
      </p>
    </main>
  )
}
