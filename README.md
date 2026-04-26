# LuminDB

**The lightweight, open-source database explorer for self-hosters.**

LuminDB is a single-binary, web-based PostgreSQL management tool built with **Go** and **React**. Designed for developers running databases on VPS environments — get the visual power of cloud dashboards without the resource overhead or external dependencies!

## Features

- **Spreadsheet-like Data Grid** — Browse, sort, and paginate through your tables with a pristine, high-performance light interface.
- **Inline Real-time Editing** — Double-click to instantly edit cells. Includes smart inputs for timestamps, dates, booleans, and texts. Automatically handles UUID serialization internally!
- **Full CRUD Support** — Add rows intuitively and securely delete records from the interface.
- **SQL Workshop** — A dedicated raw SQL console for advanced queries and bulk data manipulation directly from the UI.
- **CSV Export** — One-click download of your table data directly to a spreadsheet.
- **Docker-First & Single Binary** — The React frontend is entirely compiled into the Go binary (`go:embed`). Deploy easily by running a single command on just 512MB RAM!
- **Read-Only Mode & Auth** — Simple Basic Auth protects your instance, and a single `.env` flag instantly locks the UI into Read-Only mode — perfect for production safety.

---

## 🚀 VPS Deployment Guide

Deploying LuminDB securely to a remote VPS is incredibly easy due to its single-binary architecture. The recommended path is via Docker.

### Step 1: Clone and Build
SSH into your VPS and pull the code to build the Docker image natively. This will seamlessly compile the React frontend into the Go binary.
```bash
git clone https://github.com/Dearbornadeolu/LuminDB-.git
cd LuminDB-
docker build -t my-lumindb .
```

### Step 2: Run the Application
Start the container. If port `8080` is already taken by another Go app or service on your VPS, it will fail to start. **You can easily map it to an open port** by changing the left side of the `-p` flag (e.g. `-p 9090:8080` will expose it on port 9090).

```bash
docker run -d \
  --name lumindb \
  --restart unless-stopped \
  -p 8080:8080 \
  -e DATABASE_URL="postgres://user:pass@host.docker.internal:5432/db" \
  -e APP_PASSWORD="SuperSecretPassword123!" \
  -e READ_ONLY="false" \
  my-lumindb
```

### Step 3: Secure it with Caddy (Optional but Highly Recommended)
Never transmit raw database tables over unencrypted HTTP. Use [Caddy](https://caddyserver.com/) to automatically attach free SSL certificates.

1. Edit your proxy config (`/etc/caddy/Caddyfile`):
```caddy
db.yourdomain.com {
    reverse_proxy localhost:8080
}
```
2. Restart Caddy: `sudo systemctl restart caddy`

You now have a production-ready, heavily secured GUI for your database.

### Alternative: Dokploy / Coolify (Self-hosted PaaS)
If you manage your servers using a tool like [Dokploy](https://dokploy.com/) or Coolify:
1. Create a new Application.
2. Select **Docker Image** as your deployment source.
3. Input `ghcr.io/dearbornadeolu/lumindb:latest` as the image name.
4. Add your `DATABASE_URL` and `APP_PASSWORD` to the Environment Variables.
5. Set the container port to `8080`.
6. Click Deploy! Your PaaS will automatically spin it up and handle the SSL domains for you.

---

## 💻 Local Development (Source)

```bash
# Prerequisites: Go 1.25+, Node 20+

# 1. Build the React frontend
cd frontend && npm install && npm run build && cd ..

# 2. Build the Go binary
go build -ldflags="-s -w" -o lumindb ./cmd/lumindb

# 3. Run it (Change PORT if 8080 is blocked)
PORT=3000 DATABASE_URL="postgres://user:pass@localhost:5432/db" ./lumindb
```


---

## Configuration

Configure LuminDB dynamically through environment variables.

| Variable | Required | Default | Description |
|---|---|---|---|
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `PORT` | No | `8080` | HTTP server port |
| `APP_PASSWORD` | No | `""` | Auth password (leave empty to disable, but highly discouraged) |
| `READ_ONLY` | No | `true` | Setting to `false` enables Add/Edit/Delete actions. |
| `DEV_MODE` | No | `false` | Enable verbose logging |
| `QUERY_TIMEOUT` | No | `30` | Query execution limit in seconds |

---

## Technology Stack

| Architecture Layer          | Tools Used |
|-----------------------------|------------|
| **Backend**                 | Go 1.25+, `go-chi` (Router), `pgx/v5` (Driver) |
| **Frontend**                | React + Vite, Typescript |
| **Grid Engine & Storage**   | TanStack Table, Zustand |
| **Styling**                 | TailwindCSS v4, Google Fonts (Inter, JetBrains Mono) |
| **Deployment Mechanism**    | `go:embed` asset serving & Alpine Docker image |

---

## Contributing

We welcome contributions to expand database support or add UI features!

```bash
# Clone the repo
git clone https://github.com/Dearbornadeolu/LuminDB-.git
cd LuminDB-

# Follow the guidelines in docs/GUIDELINES.md for coding standards!
```

## License

MIT — see [LICENSE](LICENSE) for details.

---

<p align="center">
  <strong>LuminDB</strong> — Visibility without complexity.
</p>
