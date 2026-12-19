# Quorum: Live Polling Tool

Real-time polling app. Creators log in, publish a poll (2 to 10 options), share a link or QR code, and watch votes arrive live over WebSockets.

**Stack:** React 19, Vite, Tailwind v4, lucide-react | Go 1.25, Gin | MongoDB (Go driver v2) | Redis (go-redis v9, Pub/Sub) | gorilla/websocket | JWT + bcrypt

## Run locally

Prerequisites: Go 1.25+, Node 20+, Docker (for MongoDB and Redis).

```bash
# 1. databases
docker compose up -d

# 2. backend (http://localhost:8080)
cd backend
cp .env.example .env
go mod tidy          # downloads dependencies and creates go.sum (first run only)
go run ./cmd/server

# 3. frontend (http://localhost:5173), in a second terminal
cd frontend
cp .env.example .env
npm install
npm run dev
```

No Docker? Use a free MongoDB Atlas URI for `MONGO_URI` and an Upstash `rediss://...` URL for `REDIS_URL`.

## Architecture

```
React (Vite) --REST--> Gin API --> MongoDB (users, polls, votes)
     ^                    |
     |                    +--> Redis: counters, voter set, Pub/Sub
     +----WebSocket---- Hub <--- Redis PSUBSCRIBE pollupdates:*
```

### API
| Method | Path | Auth |
|---|---|---|
| POST | /api/auth/register, /api/auth/login | no |
| GET | /api/auth/me | yes |
| POST | /api/polls | yes |
| GET | /api/my/polls | yes |
| GET | /api/polls/:id | optional |
| POST | /api/polls/:id/vote | optional |
| PATCH | /api/polls/:id/status | owner |
| DELETE | /api/polls/:id | owner |
| GET (WS) | /ws/polls/:id | no |

### Redis design
- `poll:<id>:votes` (hash, optionId -> count): atomic `HINCRBY` counters, the fast source for live results.
- `poll:<id>:voters` (set): `SADD` returns 0 for a repeat voter, which makes the one-vote-per-voter check atomic.
- Channel `pollupdates:<id>`: after each vote the API publishes the new totals. Every server instance runs one `PSUBSCRIBE` and forwards messages to its local WebSocket clients, so you can run several instances behind a load balancer.

### MongoDB design
- `users`: unique index on `email`.
- `polls`: question, options (`id`, `text`, `votes`), `creatorId`, `active`, `totalVotes`. Counts are synced on every vote with a positional `$inc`.
- `votes`: one document per vote with a unique index on `(pollId, voterKey)`. This is the durable duplicate guard if Redis loses data.
- If Redis counters are missing, they are re-seeded from MongoDB automatically.

### Voter identity
Logged-in users are identified by user id. Anonymous visitors use a random id stored in the browser (`localStorage`). A determined person can clear it and vote again; true prevention would need accounts or CAPTCHA.

## Deployment
- **Backend:** deploy `backend/` (a Dockerfile is included) to Render, Railway or Fly.io. Set `MONGO_URI`, `REDIS_URL`, `JWT_SECRET`, `CORS_ORIGINS=https://your-frontend-domain`. The platform must support WebSockets.
- **Frontend:** deploy `frontend/` to Vercel or Netlify with `VITE_API_URL=https://your-backend-domain`. Add a rewrite of all paths to `/index.html` so `/poll/:id` links work.
