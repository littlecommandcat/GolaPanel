import { useState, type FormEvent } from 'react'
import type { Bot } from './types'

const durations = [
  { label: '1 hour', seconds: 3600 },
  { label: '1 day', seconds: 86400 },
  { label: '7 days', seconds: 604800 },
  { label: '30 days', seconds: 2592000 },
  { label: 'Until lifted', seconds: 0 },
]

async function request(method: string, path: string, body?: unknown): Promise<string | null> {
  try {
    const res = await fetch(`/api/dash${path}`, {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    })
    if (res.ok) return null
    const data: { error?: string } = await res.json()
    return data.error ?? 'Request failed'
  } catch {
    return 'Request failed'
  }
}

function useAction(onChange: () => Promise<void>) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function run(method: string, path: string, body?: unknown) {
    setPending(true)
    const failure = await request(method, path, body)
    setError(failure)
    if (!failure) await onChange()
    setPending(false)
    return !failure
  }

  return { pending, error, run }
}

function ActionError({ error }: { error: string | null }) {
  return error ? (
    <p className="error" role="alert">
      {error}
    </p>
  ) : null
}

export function BotActions({ bot, onChange }: { bot: Bot; onChange: () => Promise<void> }) {
  const { pending, error, run } = useAction(onChange)
  const [open, setOpen] = useState(false)
  const [duration, setDuration] = useState(3600)
  const [reason, setReason] = useState('')

  function disconnect() {
    if (window.confirm(`Disconnect ${bot.name}? All of its players will be destroyed.`)) {
      run('POST', `/bots/${bot.userId}/disconnect`)
    }
  }

  async function suspend(event: FormEvent) {
    event.preventDefault()
    const body = { durationSeconds: duration, reason: reason.trim() }
    if (await run('PUT', `/suspensions/${bot.userId}`, body)) setOpen(false)
  }

  return (
    <>
      {open ? (
        <form className="suspend-form" onSubmit={suspend}>
          <label>
            Duration
            <select value={duration} onChange={(e) => setDuration(Number(e.target.value))}>
              {durations.map(({ label, seconds }) => (
                <option key={seconds} value={seconds}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            Reason (optional)
            <input value={reason} maxLength={200} onChange={(e) => setReason(e.target.value)} />
          </label>
          <div className="actions">
            <button className="action" type="submit" disabled={pending}>
              Confirm suspension
            </button>
            <button className="action" type="button" disabled={pending} onClick={() => setOpen(false)}>
              Cancel
            </button>
          </div>
        </form>
      ) : (
        <div className="actions">
          <button className="disconnect-action" type="button" disabled={pending} onClick={disconnect}>
            Disconnect
          </button>
          <button className="suspend-action" type="button" disabled={pending} onClick={() => setOpen(true)}>
            Suspend
          </button>
        </div>
      )}
      <ActionError error={error} />
    </>
  )
}

export function UnsuspendAction({ userId, onChange }: { userId: string; onChange: () => Promise<void> }) {
  const { pending, error, run } = useAction(onChange)

  return (
    <>
      <div className="actions">
        <button
          className="action"
          type="button"
          disabled={pending}
          onClick={() => run('DELETE', `/suspensions/${userId}`)}
        >
          Lift suspension
        </button>
      </div>
      <ActionError error={error} />
    </>
  )
}
