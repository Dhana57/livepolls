# Quorum — Real-Time Live Polling Tool

A full-stack live polling web application: **Create poll → Share link → Audience votes → Live results** with zero page refreshes.

## Live Links
- **Frontend (Vercel):** https://livepolls-dun.vercel.app
- **Backend Health Check (Render):** https://livepolls-12.onrender.com/health
- **Demo Video (3–5 min):** Add your Unlisted YouTube or Google Drive link here after uploading

> **Note for reviewers:** The backend runs on Render's free tier. If it has been idle, the first request may take ~50 seconds to wake up. Opening the `/health` link once wakes it right up.

## Tech Stack
- **Frontend:** React + Vite (`frontend/`, deployed on Vercel)
- **Backend:** Go + Gin Framework (`backend/`, containerized with Docker on Render)
- **Database:** MongoDB Atlas (`livepolls` — persistent users, polls, and votes)
- **Real-Time & Caching:** Upstash Redis (fast vote counters, duplicate-vote lock, Pub/Sub) + WebSockets (`/ws/polls/:id`)

## Key Decisions
1. **Separated Concerns:** `frontend/` and `backend/` live in independent folders. Inside `backend/`, Go follows a clean layout: `cmd/server/main.go` (entry point), `internal/config` (env + DB/Redis setup), `internal/models` (structs + tags), `internal/middleware` (CORS + JWT auth), `internal/handlers` (REST + WebSocket handlers), and `internal/realtime` (WebSocket Hub + Redis Pub/Sub).
2. **MongoDB + Redis Split:** MongoDB permanently stores users, polls, and vote records with unique indexes. Redis handles high-speed vote counting, duplicate-vote prevention, and Pub/Sub broadcasting so updates reach every connected browser immediately without polling the database.
3. **Authentication & Backend Validation:** Passwords are hashed and protected routes require JWT authentication (`Authorization: Bearer <token>`). Request bodies and IDs are validated on the Go backend before touching MongoDB.
4. **Cloud TLS in Docker:** Added `ca-certificates` to the multi-stage Alpine Docker image so Render can securely connect to MongoDB Atlas (`mongodb+srv://`) and Upstash Redis (`rediss://`).
5. **SPA Routing & CORS:** Configured `vercel.json` rewrites so refreshing direct poll links avoids `404` errors, scoped `VITE_API_URL` to Production in Vercel, and matched `CORS_ORIGINS` strictly to `https://livepolls-dun.vercel.app` on Render.

## How to Run Locally

### Prerequisites
- Go installed (1.22+ recommended)
- Node.js (18+) & npm
- MongoDB Atlas URI and Upstash Redis URL (or local MongoDB/Redis)

### 1. Start the Backend
```bash
cd backend
cp .env.example .env
# Fill in MONGO_URI, MONGO_DB, REDIS_URL, JWT_SECRET, CORS_ORIGINS=http://localhost:5173
go mod download
go run ./cmd/server/main.go
