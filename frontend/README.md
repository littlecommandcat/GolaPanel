# Frontend

Web interface for GolaPanel, built with React, TypeScript and Vite.

## Requirements

- Node.js 20.19 or later in the 20.x line, or 22.12 or later
- The [backend](../backend/README.md) running on `http://127.0.0.1:8080`

## Development

```sh
npm install
npm run dev
```

Open `http://localhost:5173`. Requests to `/api` are proxied to the backend. If the backend uses another address, change the proxy in `vite.config.ts`.

## Scripts

| Command | Description |
| --- | --- |
| `npm run dev` | Start the development server |
| `npm run build` | Check types and build to `dist` |
| `npm run preview` | Serve the built files locally |

## Pages

| Path | Access | Description |
| --- | --- | --- |
| `/` | Public | Login page. Logged-in users are sent to `/status`. |
| `/status` | Logged in | Players, uptime, memory and CPU usage |
| `/dashboard` | Admin | Manage connected bots and suspensions |

## Deployment

Serve `dist` with any static web server, and configure it to:

- forward `/api` to the backend
- return `index.html` for `/status` and `/dashboard`

Use the same domain for both, because login relies on a session cookie.
