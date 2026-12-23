import type { User } from '../types'

export default function Dashboard({ user }: { user: User }) {
  return (
    <main className="page">
      <h1>Dashboard</h1>
      <p className="muted">{user.global_name || user.username}</p>
    </main>
  )
}
