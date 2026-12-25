import { useEffect, useState } from 'react'
import type { Stats } from '../types'

const refreshInterval = 10_000

async function fetchStats(): Promise<Stats | null> {
  try {
    const res = await fetch('/api/status')
    return res.ok ? await res.json() : null
  } catch {
    return null
  }
}

function formatUptime(ms: number) {
  const minutes = Math.floor(ms / 60_000)
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)
  return [days && `${days}d`, (days || hours) && `${hours}h`, `${minutes % 60}m`].filter(Boolean).join(' ')
}

const formatMemory = (bytes: number) => `${(bytes / 1024 / 1024).toFixed(1)} MB`
const formatLoad = (load: number) => `${(load * 100).toFixed(1)}%`

export default function StatusPage() {
  const [stats, setStats] = useState<Stats | null>()

  useEffect(() => {
    let active = true
    const load = () =>
      fetchStats().then((result) => {
        if (active) setStats(result)
      })
    load()
    const timer = setInterval(load, refreshInterval)
    return () => {
      active = false
      clearInterval(timer)
    }
  }, [])

  const items = stats && [
    { label: 'Players', value: stats.players },
    { label: 'Playing', value: stats.playingPlayers },
    { label: 'Uptime', value: formatUptime(stats.uptime) },
    { label: 'Memory used', value: formatMemory(stats.memory.used) },
    { label: `System CPU (${stats.cpu.cores} cores)`, value: formatLoad(stats.cpu.systemLoad) },
    { label: 'Golalink CPU', value: formatLoad(stats.cpu.lavalinkLoad) },
  ]

  return (
    <main className="content">
      <h1>Status</h1>
      {items ? (
        <dl className="stats">
          {items.map((item) => (
            <div key={item.label} className="stat">
              <dt>{item.label}</dt>
              <dd>{item.value}</dd>
            </div>
          ))}
        </dl>
      ) : (
        <p className="empty">{stats === undefined ? 'Loading...' : 'Failed to load status'}</p>
      )}
    </main>
  )
}
