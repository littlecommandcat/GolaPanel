# Backend

Go API server for GolaPanel. It handles Discord login and forwards requests to the Golalink API.

## Requirements

- Go 1.27.3 or later
- A Discord application with a bot token
- A Golalink node with an admin key

## Setup

1. Copy `.env.example` to `.env` and fill in the values.
2. Add the value of `DISCORD_REDIRECT_URL` to the OAuth2 redirects of your Discord application.
3. Start the server from this directory, so that `.env` is found:

```sh
go run ./cmd/server
```

To build a binary:

```sh
go build ./cmd/server
```

## Configuration

| Variable | Required | Description |
| --- | --- | --- |
| `HOST` | No | Listen address. Defaults to `127.0.0.1`. |
| `PORT` | No | Listen port. Defaults to `8080`. |
| `DISCORD_BOT_TOKEN` | Yes | Used to look up bot names and avatars. |
| `DISCORD_CLIENT_ID` | Yes | OAuth2 client ID. |
| `DISCORD_CLIENT_SECRET` | Yes | OAuth2 client secret. |
| `DISCORD_REDIRECT_URL` | Yes | OAuth2 callback URL, ending in `/api/auth/discord/callback`. |
| `SESSION_SECRET` | No | Signs login sessions, at least 32 characters. If empty, a random one is generated and all users are logged out on restart. |
| `ADMINS` | No | JSON array of Discord user IDs allowed into the dashboard, e.g. `["123","456"]`. |
| `GOLALINK_URL` | Yes | Golalink URL, ending in `/v4`. |
| `GOLALINK_ADMIN_KEY` | Yes | Golalink admin key, used for bots and suspensions. |
| `GOLALINK_PASSWORD` | No | Golalink connection password. The status page needs it unless `/v4/stats` is public. |

## API

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| GET | `/api/health` | Public | Health check |
| GET | `/api/auth/discord/login` | Public | Start Discord login |
| GET | `/api/auth/discord/callback` | Public | Discord login callback |
| GET | `/api/auth/me` | Logged in | Current user |
| POST | `/api/auth/logout` | Public | Clear the session cookie |
| GET | `/api/status` | Logged in | Golalink statistics |
| GET | `/api/dash/bots` | Admin | List connected bots |
| POST | `/api/dash/bots/:userId/disconnect` | Admin | Disconnect a bot |
| GET | `/api/dash/suspensions` | Admin | List suspended bots |
| PUT | `/api/dash/suspensions/:userId` | Admin | Suspend a bot |
| DELETE | `/api/dash/suspensions/:userId` | Admin | Lift a suspension |

The suspend request takes an optional JSON body. A duration of `0` lasts until the suspension is lifted.

```json
{ "durationSeconds": 3600, "reason": "Spam" }
```
