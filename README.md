# 🔦 LuminDB

**The lightweight, open-source database explorer for self-hosters.**

LuminDB is a single-binary, web-based PostgreSQL management tool built with **Go** and **React**. Designed for developers running databases on VPS environments — get the visual power of Supabase without the resource overhead.

---

## ✨ Features

- 📊 **Spreadsheet-like Data Grid** — Browse, sort, and paginate through your tables with a high-performance grid view.
- 🔍 **Schema Explorer** — Navigate tables, views, columns, primary keys, and foreign key relationships.
- ✏️ **Inline Editing** — Double-click to edit cells, with every write wrapped in a transaction for safety.
- 🔒 **Read-Only Mode** — Flip a flag to disable all writes — perfect for production.
- 🐳 **Docker-First** — One command to deploy. Runs on 512MB RAM. ~25MB image.
- 🔑 **Simple Auth** — Protect your instance with a single password. No complex IAM setup.

## 🚀 Quick Start

### Docker (Recommended)

```bash
docker run -d \
  --name lumindb \
  -p 8080:8080 \
  -e DATABASE_URL="postgres://user:pass@your-db-host:5432/dbname" \
  -e APP_PASSWORD="your-secret-password" \
  ghcr.io/lumindb/lumindb:latest
```

Then open [http://localhost:8080](http://localhost:8080).

### Docker Compose

```yaml
version: '3.8'

services:
  lumindb:
    image: ghcr.io/lumindb/lumindb:latest
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgres://user:pass@db:5432/dbname
      APP_PASSWORD: your-secret-password
      READ_ONLY: "true"
```

### Build from Source

```bash
# Prerequisites: Go 1.22+, Node 20+

# Build frontend
cd frontend && npm ci && npm run build && cd ..

# Build Go binary (embeds frontend)
go build -ldflags="-s -w" -o lumindb ./cmd/lumindb

# Run
DATABASE_URL="postgres://..." ./lumindb
```

## ⚙️ Configuration

All configuration is via environment variables — no config files needed.

| Variable | Required | Default | Description |
|---|---|---|---|
| `DATABASE_URL` | ✅ | — | PostgreSQL connection string |
| `PORT` | ❌ | `8080` | HTTP server port |
| `APP_PASSWORD` | ❌ | `""` | Auth password (empty = no auth) |
| `READ_ONLY` | ❌ | `true` | Disable all write operations |
| `DEV_MODE` | ❌ | `false` | Enable debug logging |
| `QUERY_TIMEOUT` | ❌ | `30` | Query timeout in seconds |
| `MAX_PAGE_SIZE` | ❌ | `100` | Max rows per page |

## 🏗️ Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.22+ with [Chi](https://github.com/go-chi/chi) router |
| Database Driver | [pgx/v5](https://github.com/jackc/pgx) |
| Frontend | React + [Vite](https://vitejs.dev/) + [TanStack Table](https://tanstack.com/table) |
| Styling | Tailwind CSS |
| Deployment | Docker (multi-stage, `scratch` base) |

## 🗺️ Roadmap

- [x] Phase 1: Read-only data explorer with auth
- [ ] Phase 2: Inline editing, row CRUD, FK navigation
- [ ] Phase 3: SQL console (Monaco), CSV/JSON export, JSONB editor

## 🤝 Contributing

We welcome contributions! To get started:

```bash
# Clone the repo
git clone https://github.com/your-org/lumindb.git
cd lumindb

# Start a local PostgreSQL
docker compose up -d db

# Run backend (hot reload)
make dev-backend

# Run frontend (another terminal)
make dev-frontend

# Open http://localhost:5173
```

## 📄 License

MIT — see [LICENSE](LICENSE) for details.

---

<p align="center">
  <strong>LuminDB</strong> — Visibility without complexity.
</p>
