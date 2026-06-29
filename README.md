# 🎛️ Tunely Server (Backend)

The Go backend server for the Tunely music ecosystem.

---

## 💡 The Inspiration
This Go server was developed to explore and build robust client-server communications. Specifically, it was designed as a practice environment for:
* **System Communications & Protocols:** Setting up secure JSON APIs and WebSocket channels.
* **Third-Party API Integration:** Practicing robust, failure-tolerant round-trips to external public metadata APIs (MusicBrainz and Last.fm) to enrich local music metadata.
* **High-Performance Caching:** Storing external query results in PostgreSQL to minimize outgoing network overhead and improve client response latencies.

---

## ✨ Features

### 🖼️ Thumbnail Resolution (`/thumbnail`)
* **Multi-tiered Lookup:** When requested for an artist/album thumbnail, the server resolves in order:
  1. **Local cache:** Checks its PostgreSQL cache table (`thumbnail_cache`).
  2. **MusicBrainz:** Queries the Cover Art Archive release search API.
  3. **Last.fm:** Queries the `album.getinfo` API.
* **Detailed Logs:** Prints clear, formatted console logs for incoming requests, cache hits/misses, and details about external API round-trips.

### 💬 WebSockets (`/ws`)
* **Real-time Synchronization Hub:** Coordinates client connections using a websocket connection hub.
* **Now Playing Broadcasts:** Automatically broadcasts what one user is listening to (track title, artist, album, and current playback position) to their connected partner in real-time.
* **Interactive Reactions:** Handles emoji reaction broadcasts between paired users with millisecond latencies.

---

## 🛠️ Architecture

* **Language & Runtime:** Go (1.22+)
* **Database:** PostgreSQL (for cache and history persistent storage).
* **Router:** Go standard `http.ServeMux` (leveraging standard method-based routing patterns).
* **Real-time engine:** WebSockets via `github.com/gorilla/websocket`.
* **CORS:** Middleware configuring allowed cross-origins to support dev clients.

---

## 🚀 Getting Started

### 📋 Prerequisites
* Go SDK (1.22+)
* Docker & Docker Compose (to run PostgreSQL instance)

### ⚙️ Run the Server

1. Navigate to the directory:
   ```bash
   cd Dev/code/backend/tunely-server
   ```

2. Start database services using Docker Compose:
   ```bash
   docker compose up -d
   ```

3. Configure environment variables in `.env` (copy and customize from `.env.example` if available):
   ```env
   PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=tunely
   LASTFM_API_KEY=your_lastfm_api_key_here
   ```

4. Download dependencies:
   ```bash
   go mod download
   ```

5. Start the server:
   ```bash
   go run cmd/server/main.go
   ```
