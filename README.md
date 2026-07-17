# Grafana Loki Stack — Log Management POC

> **Proof of Concept** for centralized log management, running entirely on Docker using the **Grafana Loki stack** (Loki + Alloy + Grafana).

The demo application uses [**Rately**](https://github.com/JonathanGunawan30/rately). All application logs (structured JSON + SQL query logs) are automatically collected, stored, and visualized without any manual log shipping.

---

## Architecture

![Architecture](architecture.png)

| Component | Role | Image |
|-----------|------|-------|
| **Go App (Rately)** | REST API that outputs structured JSON logs to stdout via Logrus | Built from `Dockerfile` |
| **Grafana Alloy** | Log collector — discovers containers via Docker socket, parses JSON fields, and forwards logs to Loki | `grafana/alloy:v1.9.0` |
| **Grafana Loki** | Log aggregation & storage — indexes labels, stores log chunks on local filesystem | `grafana/loki:3.5.0` |
| **Grafana** | Visualization & querying — pre-provisioned with Loki datasource, accessible at `:3001` | `grafana/grafana:11.6.0` |

**Flow:** The Go application writes structured JSON logs to `stdout` → Docker captures container output and exposes it via the Docker socket → Grafana Alloy discovers all running containers and scrapes their logs in real-time → Alloy parses the JSON log lines, extracts labels like `level`, and pushes them to Grafana Loki via HTTP → Loki indexes and stores the logs → Grafana queries Loki using LogQL and visualizes the results in dashboards and the Explore view.


---

## Tech Stack (Application)

| Technology | Usage |
|------------|-------|
| Go 1.26 | Language |
| Fiber v3 | HTTP framework |
| GORM | ORM |
| Logrus | Structured logging (JSON) |
| MySQL 8.0 | Database |
| Viper | Configuration |

---

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (with Docker Compose v2)

That's it. No Go, no MySQL, no other tooling needed.

---

## Quick Start

### 1. Clone & Configure

```bash
git clone https://github.com/JonathanGunawan30/grafana-loki-poc.git
cd grafana-loki-poc
cp .env.example .env
```

Edit `.env` and set a database password (MySQL 8 requires non-empty password):

```env
DB_HOST=db
DB_PORT=3306
DB_PASSWORD=secret
```

### 2. Start All Services

```bash
docker compose up -d
```

### 3. Run Database Migrations

```bash
docker compose exec db mysql -uroot -psecret rately < database/migrations/000001_create_users_table.up.sql
docker compose exec db mysql -uroot -psecret rately < database/migrations/000002_create_products_table.up.sql
docker compose exec db mysql -uroot -psecret rately < database/migrations/000003_create_reviews_table.up.sql
```

### 4. Verify

```bash
docker compose ps
```

All 6 services should be running: `app`, `db`, `loki`, `alloy`, `grafana`, `loadgen`.

---

## Accessing Services

| Service | URL | Credentials |
|---------|-----|-------------|
| **Grafana** | http://localhost:3001 | No login required (anonymous admin) |
| **App API** | http://localhost:3000/api | `X-API-Key: api_key` |
| **Loki API** | http://localhost:3100 | — |

---

## Exploring Logs in Grafana

1. Open **http://localhost:3001**
2. Go to **Explore** (compass icon in sidebar)
3. Select **Loki** datasource (should be default)

### Example LogQL Queries

```logql
# All application logs
{container=~".*app.*"} | json

# Filter by log level
{container=~".*app.*"} | json | level="error"
{container=~".*app.*"} | json | level="warning"
{container=~".*app.*"} | json | level="info"

# Search for specific text
{container=~".*app.*"} |= "Unauthorized"
{container=~".*app.*"} |= "not found"

# Logs from all containers
{container=~".+"}

# Metrics: error rate per minute
rate({container=~".*app.*"} | json | level="error" [1m])

# Metrics: total log volume per minute
rate({container=~".+"} [1m])

# Count errors over time
count_over_time({container=~".*app.*"} | json | level="error" [5m])
```

---

## Load Generator

The `loadgen` service automatically generates mixed API traffic every **3 seconds**:

| Scenario | Endpoint | Expected Response |
|----------|----------|-------------------|
| ✅ List users (public) | `GET /api/users` | 200 |
| ✅ List products (public) | `GET /api/products` | 200 |
| ✅ Get product detail | `GET /api/products/1` | 200 |
| ✅ Get product reviews | `GET /api/products/1/reviews` | 200 |
| ✅ Get review detail | `GET /api/reviews/1` | 200 |
| ✅ Update product (auth) | `PUT /api/products/1` | 200 |
| ✅ Create review (auth) | `POST /api/reviews` | 201 |
| ❌ No API key | `POST /api/products` | 401 |
| ❌ Wrong API key | `DELETE /api/products/1` | 401 |
| ❌ Not found | `GET /api/products/99999` | 404 |
| ❌ Invalid body | `POST /api/users/register` | 400 |
| ❌ Duplicate email | `POST /api/users/register` | 409 |

Adjust the interval via the `DELAY` environment variable in `docker-compose.yml`.

---

## How It Works

### Log Flow

```
App logs to stdout (JSON via Logrus)
        ↓
Docker captures container stdout/stderr
        ↓
Alloy discovers containers via Docker socket (/var/run/docker.sock)
        ↓
Alloy scrapes logs, parses JSON, extracts labels (level, msg)
        ↓
Alloy pushes to Loki via HTTP (loki:3100/loki/api/v1/push)
        ↓
Loki indexes labels, stores log chunks to local filesystem
        ↓
Grafana queries Loki via LogQL
```

### Alloy Pipeline

The Alloy configuration ([`alloy/config.alloy`](alloy/config.alloy)) defines a 3-stage pipeline:

1. **Discovery** — `discovery.docker` discovers all running containers via Docker socket
2. **Relabeling** — Extracts container name and custom labels for Loki indexing
3. **Processing** — Parses JSON log lines, extracts `level` field as a Loki label
4. **Shipping** — Forwards processed logs to Loki's push API

### Grafana Provisioning

Loki datasource is auto-provisioned via [`grafana/provisioning/datasources/datasource.yml`](grafana/provisioning/datasources/datasource.yml) — no manual setup needed on first boot.

---

## Project Structure

```
grafana-loki-poc/
├── alloy/
│   └── config.alloy              # Grafana Alloy pipeline configuration
├── grafana/
│   └── provisioning/
│       └── datasources/
│           └── datasource.yml    # Auto-provision Loki datasource
├── loadgen/
│   └── run.sh                    # Load generator script
├── database/
│   └── migrations/               # SQL migration files
├── cmd/
│   └── main.go                   # App entrypoint
├── config/                       # App configuration (Viper, Logrus, GORM)
├── internal/                     # App business logic (handlers, repos, usecases)
├── docker-compose.yml            # All services definition
├── Dockerfile                    # Multi-stage Go build
├── .env                          # Environment variables
└── README.md
```

---

## Useful Commands

```bash
# Start all services
docker compose up -d

# View logs of specific service
docker compose logs app --tail 50 -f
docker compose logs alloy --tail 50 -f
docker compose logs loadgen --tail 50 -f

# Restart load generator
docker compose restart loadgen

# Stop everything
docker compose down

# Stop and remove all data (volumes)
docker compose down -v
```

---

## References

- [Grafana Loki Documentation](https://grafana.com/docs/loki/latest/)
- [Grafana Alloy Documentation](https://grafana.com/docs/alloy/latest/)
- [LogQL Query Language](https://grafana.com/docs/loki/latest/query/)
- [Rately API (Original Project)](https://github.com/JonathanGunawan30/rately)
