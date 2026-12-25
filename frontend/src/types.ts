export type User = {
  id: string
  username: string
  global_name: string
  avatar: string
  is_admin: boolean
}

export type BotSession = {
  sessionId: string;
  connected: boolean;
  players: number;
  resuming: boolean;
  timeout: number;
};

export type Bot = {
  userId: string;
  name: string;
  avatar: string;
  suspended: boolean;
  sessions: BotSession[];
};

export type Bots = Bot[];

export type Suspension = {
  userId: string;
  name: string;
  avatar: string;
  reason: string;
  createdAt: number;
  until: number | null;
};

export type Stats = {
  players: number;
  playingPlayers: number;
  uptime: number;
  memory: { free: number; used: number; allocated: number; reservable: number };
  cpu: { cores: number; systemLoad: number; lavalinkLoad: number };
};
