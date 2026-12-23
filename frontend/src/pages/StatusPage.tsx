import type { User } from '../types'

export default function StatusPage({ user }: { user: User }) {
  return (
    <main className="page">
      <h1>Status</h1>
      <p className="muted">{user.global_name || user.username}</p>
    </main>
  )
}
