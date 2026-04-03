# KickLive

A self-hosted football live streaming server. Run it on any PC from the terminal connect your HLS stream sources, share the URL, and let people watch and chat together.

## Quick Start

```bash
go mod tidy
go build -o kicklive ./cmd/kicklive
./kicklive -port 8080 -secret mysecret
```

Open `http://localhost:8080` in a browser.

## Flags

| Flag      | Default      | Description                        |
|-----------|--------------|------------------------------------|
| `-port`   | `8080`       | HTTP port to listen on             |
| `-data`   | `./data`     | Directory for match persistence    |
| `-secret` | `admin1234`  | Admin secret for protected routes  |

Environment variables `PORT` and `ADMIN_SECRET` override the flags.

## Admin Panel

Navigate to the Admin panel in the browser and enter your admin secret.  
From there you can add, edit, and delete matches.

**Stream URL** point it at any HLS `.m3u8` stream. The server will proxy and rewrite the playlist so viewers never hit CORS issues.

## API

All match endpoints use `X-Admin-Secret` header for write operations.

```
GET     /api/matches
GET     /api/matches/:id
POST    /api/matches          X-Admin-Secret required
PATCH   /api/matches/:id      X-Admin-Secret required
DELETE  /api/matches/:id      X-Admin-Secret required

GET     /ws/:matchID?username=xxx    WebSocket chat
GET     /stream/:matchID             HLS stream proxy
```

## Build for multiple platforms

```bash
make release file
```

Produces binaries in `./dist/` for Linux, macOS (ARM), and Windows.

## Project Structure

```
kicklive/
├── cmd/kicklive/       Entry point
├── internal/
│   ├── config/         CLI flags & env vars
│   ├── match/          Match types + JSON store
│   ├── chat/           WebSocket hub & client
│   ├── stream/         HLS reverse proxy
│   └── api/            HTTP server, routes, handlers
└── web/static/         Embedded SPA frontend
```
