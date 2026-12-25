# GolaPanel

A web panel for managing a [Golalink](https://github.com/Golalink-Devs/Golalink) node, with Discord login.

## Features

- View node status: players, uptime, memory and CPU usage
- List connected bots with their names, avatars and sessions
- Disconnect or suspend a bot, and lift suspensions
- Restrict the dashboard to selected Discord users

## Structure

| Directory | Description |
| --- | --- |
| [`backend`](backend/README.md) | API server written in Go with Gin |
| [`frontend`](frontend/README.md) | Web interface built with React, TypeScript and Vite |

## Quick start

You need Go, Node.js, a Discord application with a bot token, and a Golalink node with an admin key.

1. Clone the repository:

```sh
git clone https://github.com/littlecommandcat/GolaPanel.git
cd GolaPanel
```

2. Copy `backend/.env.example` to `backend/.env` and fill in the values. See the [configuration table](backend/README.md#configuration).

3. Add `http://localhost:5173/api/auth/discord/callback` to the OAuth2 redirects of your Discord application.

4. Start the backend:

```sh
cd backend
go run ./cmd/server
```

5. Start the frontend in another terminal, from the repository root:

```sh
cd frontend
npm install
npm run dev
```

6. Open `http://localhost:5173` and log in with Discord.

To open the dashboard, your Discord user ID must be listed in `ADMINS`. Other users can only see the status page.

For production, see the [deployment notes](frontend/README.md#deployment).

## Docker

Fill in `backend/.env` as described above, then run:

```sh
docker compose up -d
```

The panel is served on `http://localhost:5173`. When using another address, update `DISCORD_REDIRECT_URL` and the redirect in your Discord application to match. `GOLALINK_URL` must be reachable from inside the container, so `localhost` does not work there.

Images for `linux/amd64` and `linux/arm64` are published to GitHub Container Registry on every push to `main` and every `v*` tag.

## License

Licensed under the [GNU General Public License v3.0](LICENSE).
