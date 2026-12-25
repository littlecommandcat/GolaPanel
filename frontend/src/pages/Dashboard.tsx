import type { ReactNode } from 'react';
import { BotActions, UnsuspendAction } from '../BotActions';
import type { Bots, Suspension } from '../types';

type Profile = { userId: string; name: string; avatar: string };

function BotHeader({ bot, children }: { bot: Profile; children: ReactNode }) {
  return (
    <div className="bot-header">
      <img src={bot.avatar} alt="" width={48} height={48} />
      <div className="bot-name">
        <a href={`https://discord.com/users/${bot.userId}`} target="_blank" rel="noopener noreferrer">
          <strong>{bot.name}</strong>
        </a>
        <span className="muted">{bot.userId}</span>
      </div>
      {children}
    </div>
  );
}

function Suspensions({
  suspensions,
  onChange,
}: {
  suspensions?: Suspension[] | null;
  onChange: () => Promise<void>;
}) {
  if (suspensions === undefined) return <p className="empty">Loading...</p>;
  if (suspensions === null) return <p className="empty">Failed to load suspensions</p>;
  if (suspensions.length === 0) return <p className="empty">No suspended bots</p>;

  return (
    <div className="bot-grid">
      {suspensions.map((item) => (
        <article key={item.userId} className="bot-card">
          <BotHeader bot={item}>
            <span className="badge bad">Suspended</span>
          </BotHeader>
          <dl className="details">
            <dt>Reason</dt>
            <dd>{item.reason || 'No reason given'}</dd>
            <dt>Since</dt>
            <dd>{new Date(item.createdAt).toLocaleString()}</dd>
            <dt>Until</dt>
            <dd>{item.until === null ? 'Lifted manually' : new Date(item.until).toLocaleString()}</dd>
          </dl>
          <UnsuspendAction userId={item.userId} onChange={onChange} />
        </article>
      ))}
    </div>
  );
}

export default function Dashboard({
  bots,
  suspensions,
  onChange,
}: {
  bots: Bots;
  suspensions?: Suspension[] | null;
  onChange: () => Promise<void>;
}) {
  const sessions = bots.flatMap((bot) => bot.sessions);
  const stats = [
    { label: 'Bots', value: bots.length },
    { label: 'Connected sessions', value: sessions.filter((s) => s.connected).length },
    { label: 'Active players', value: sessions.reduce((sum, s) => sum + s.players, 0) },
  ];

  return (
    <main className="content">
      <h1>Dashboard</h1>

      <dl className="stats">
        {stats.map((stat) => (
          <div key={stat.label} className="stat">
            <dt>{stat.label}</dt>
            <dd>{stat.value}</dd>
          </div>
        ))}
      </dl>

      <h2>Bots</h2>
      {bots.length === 0 ? (
        <p className="empty">No connected bots</p>
      ) : (
        <div className="bot-grid">
          {bots.map((bot) => {
            const activeSessions = bot.sessions.filter((s) => s.connected).length;
            const botPlayers = bot.sessions.reduce((sum, s) => sum + s.players, 0);

            return (
              <article key={bot.userId} className="bot-card">
                <BotHeader bot={bot}>
                  <span className={`badge ${bot.suspended ? 'bad' : 'good'}`}>
                    {bot.suspended ? 'Disconnected' : 'Connected'}
                  </span>
                </BotHeader>

                <p className="bot-meta">
                  <span>
                    Sessions <strong>{activeSessions} / {bot.sessions.length}</strong>
                  </span>
                  <span>
                    Players <strong>{botPlayers}</strong>
                  </span>
                </p>

                {bot.sessions.length > 0 && (
                  <ul className="sessions">
                    {bot.sessions.map((session) => (
                      <li key={session.sessionId}>
                        <code>{session.sessionId.slice(0, 8)}</code>
                        <span className={`health ${session.connected ? 'online' : 'offline'}`}>
                          {session.connected ? 'Connected' : 'Disconnected'}
                        </span>
                        <span className="muted">Players: {session.players}</span>
                      </li>
                    ))}
                  </ul>
                )}
                <BotActions bot={bot} onChange={onChange} />
              </article>
            );
          })}
        </div>
      )}
      <h2>Suspensions</h2>
      <Suspensions suspensions={suspensions} onChange={onChange} />
    </main>
  );
}
