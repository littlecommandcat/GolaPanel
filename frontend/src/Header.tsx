import { useState } from 'react'
import type { User } from './types'

const links = [
  { path: '/status', label: 'Status' },
  { path: '/dashboard', label: 'Dashboard' },
]

export default function Header({
  user,
  path,
  onLogout,
}: {
  user: User
  path: string
  onLogout: () => Promise<boolean>
}) {
  const [pending, setPending] = useState(false)
  const [failed, setFailed] = useState(false)

  async function logout() {
    setPending(true)
    setFailed(false)
    if (!(await onLogout())) {
      setFailed(true)
      setPending(false)
    }
  }

  return (
    <header className="topbar">
      <span className="brand">
        <a href="/" className="no-link-style">GolaPanel</a>
      </span>
      {user.is_admin && (
        <nav className="topbar-nav">
          {links.map((link) => (
            <a key={link.path} href={link.path} aria-current={link.path === path ? 'page' : undefined}>
              {link.label}
            </a>
          ))}
        </nav>
      )}
      <div className="topbar-user">
        {failed && (
          <span className="topbar-error" role="alert">
            Logout failed
          </span>
        )}
        {user.avatar && (
          <img
            src={`https://cdn.discordapp.com/avatars/${user.id}/${user.avatar}.png?size=64`}
            alt=""
            width={32}
            height={32}
          />
        )}
        <span className="topbar-name">{user.global_name || user.username}</span>
        <button className="logout" type="button" onClick={logout} disabled={pending}>
          Logout
        </button>
      </div>
    </header>
  )
}
