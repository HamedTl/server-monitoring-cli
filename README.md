# Sentinel

**A Linux server monitoring CLI and centralized monitoring backend built with Go.**

[![Go CI](https://github.com/HamedTl/server-monitoring-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/HamedTl/server-monitoring-cli/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/HamedTl/server-monitoring-cli)](https://github.com/HamedTl/server-monitoring-cli/releases)
![Platform](https://img.shields.io/badge/platform-Linux-blue)
![Go](https://img.shields.io/badge/language-Go-00ADD8)

Sentinel started as a lightweight Linux monitoring CLI and evolved into a multi-server monitoring project with a centralized REST API, PostgreSQL persistence, authenticated agents, and containerized development infrastructure.

It is designed to explore practical **Go backend development, Linux system programming, networking, data persistence, concurrency, and monitoring architecture**.

## Features

### Linux Monitoring CLI

- CPU usage and logical processor information.
- Memory usage and available memory.
- Disk utilization for configurable filesystem paths.
- System uptime, hostname, and load averages.
- Network interface statistics and RX/TX rates.
- Process CPU and memory usage.
- HTTP and TCP connectivity checks.
- Configurable resource threshold alerts.
- Live terminal dashboard using ANSI rendering.
- Continuous monitoring with JSON and JSONL output.
- Webhook notifications for newly triggered alerts.
- Optional systemd integration for local monitoring.

### Centralized Monitoring (V4)

- Dedicated Go REST API for metrics ingestion.
- Periodic monitoring with a separate Linux agent.
- PostgreSQL-backed snapshot storage.
- Registration and identification of monitoring agents.
- Agent-specific Bearer Token authentication.
- Separate API read token for querying metrics.
- Latest server status and historical metrics endpoints.
- Duplicate snapshot prevention using database constraints.
- Retries with exponential backoff for temporary delivery failures.
- Docker Compose environment for backend development.
- Unit tests, database integration tests, and GitHub Actions CI.

## Technology Stack

| Component | Technology |
|---|---|
| Language | Go |
| CLI and collectors | Go Standard Library |
| Backend HTTP server | `net/http` |
| Database | PostgreSQL |
| PostgreSQL driver | `pgx/v5` |
| Persistence | `database/sql` |
| Containers | Docker and Docker Compose |
| Authentication | Bearer Tokens and SHA-256 token hashes |
| Testing | `testing`, `httptest`, Go Race Detector |
| CI | GitHub Actions |
| Linux integration | procfs, system calls, systemd |

## Architecture

```mermaid
flowchart TD
    A[Linux Server A] --> AG1[Sentinel Agent]
    B[Linux Server B] --> AG2[Sentinel Agent]
    C[Linux Server C] --> AG3[Sentinel Agent]

    AG1 -->|HTTP POST / HTTPS| API
    AG2 -->|HTTP POST / HTTPS| API
    AG3 -->|HTTP POST / HTTPS| API

    API[Go REST API] --> AUTH[Authentication and Validation]
    AUTH --> DB[(PostgreSQL)]

    CLIENT[API Client] -->|Authenticated GET Requests| API
```

Each agent collects Linux system metrics using the existing monitoring packages and periodically sends a snapshot to the centralized backend.

The backend authenticates the agent, validates the incoming payload, and stores monitoring data in PostgreSQL.

API clients can retrieve registered servers, the latest snapshot, and historical metrics.

The original `sentinel` CLI continues to work independently of the centralized backend.

## Project Structure

```text
server-monitoring-cli/
├── cmd/
│   ├── sentinel/           # Local monitoring CLI
│   ├── sentinel-agent/     # Periodic metrics sender
│   └── sentinel-server/    # Central REST API
│
├── internal/
│   ├── agent/              # Agent delivery and retry logic
│   ├── alerts/             # Resource thresholds
│   ├── api/                # REST API handlers
│   ├── cli/                # CLI commands and flags
│   ├── collector/          # Linux metrics collection
│   ├── contract/           # API payload validation
│   ├── dashboard/          # Terminal dashboard
│   ├── health/             # HTTP and TCP checks
│   ├── history/            # JSONL logging
│   ├── model/              # Monitoring data structures
│   ├── monitor/            # Snapshot collection
│   ├── notify/             # Webhook notifications
│   ├── output/             # Text and JSON output
│   └── store/              # PostgreSQL repository
│
├── migrations/
│   └── 001_init.sql
│
├── deploy/
│   └── systemd/
│       └── sentinel.service
│
├── .github/workflows/
│   └── ci.yml
│
├── compose.yaml
├── Dockerfile.server
├── .env.example
├── go.mod
└── README.md
```

## Requirements

For local CLI and agent development:

- Linux.
- Go 1.26.5 or newer, as required by `go.mod`.

For the centralized backend:

- Docker Engine.
- Docker Compose plugin.
- `curl` for API testing.
- `openssl` for generating random development credentials.

The included Compose configuration uses PostgreSQL 16.

## Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/HamedTl/server-monitoring-cli.git
cd server-monitoring-cli
```

### 2. Build the Applications

```bash
mkdir -p bin

go build -o bin/sentinel ./cmd/sentinel
go build -o bin/sentinel-agent ./cmd/sentinel-agent
go build -o bin/sentinel-server ./cmd/sentinel-server
```

There are three executables:

| Executable | Purpose |
|---|---|
| `sentinel` | Run local Linux monitoring commands |
| `sentinel-agent` | Collect and send metrics to the backend |
| `sentinel-server` | Serve the REST API and manage agents |

### 3. Run the Local CLI

Get a system overview:

```bash
./bin/sentinel status
```

Get JSON output:

```bash
./bin/sentinel status --json
```

Start the terminal dashboard:

```bash
./bin/sentinel dashboard --interval 2s
```

Press `q` followed by Enter, or use `Ctrl+C`, to exit the dashboard.

## CLI Usage

### Resource Monitoring

```bash
# CPU
./bin/sentinel cpu

# Memory
./bin/sentinel memory

# Disk usage
./bin/sentinel disk --path /

# System information
./bin/sentinel system

# Network interfaces
./bin/sentinel network --interval 2s

# Top processes by CPU
./bin/sentinel processes --sort cpu --limit 10

# Top processes by memory
./bin/sentinel processes --sort memory --limit 10
```

### Health Checks

```bash
# HTTP endpoint
./bin/sentinel check \
  --url https://example.com \
  --timeout 3s

# TCP connectivity
./bin/sentinel check \
  --tcp localhost:5432
```

### Resource Thresholds

```bash
./bin/sentinel status \
  --cpu-warning 80 \
  --memory-warning 85 \
  --disk-warning 90
```

A threshold value of `0` disables that specific warning.

### Continuous Monitoring

```bash
./bin/sentinel watch --interval 5s
```

Append snapshots to a JSONL file:

```bash
./bin/sentinel watch \
  --interval 5s \
  --log metrics.jsonl
```

### Webhook Notifications

Configure a webhook endpoint:

```bash
export SENTINEL_WEBHOOK_URL="https://your-endpoint.example/alerts"
```

Then run:

```bash
./bin/sentinel watch \
  --interval 5s \
  --cpu-warning 80 \
  --memory-warning 85
```

Webhook notifications are sent when configured resource alerts become active. The current implementation keeps deduplication state in memory.

Use an endpoint you control and ensure it accepts Sentinel's JSON payload.

## Centralized Backend Setup

The following setup is intended for local development.

### 1. Configure Environment Variables

Create a local environment file:

```bash
cp .env.example .env
```

Generate separate random values for `POSTGRES_PASSWORD` and `SENTINEL_READ_TOKEN`:

```bash
openssl rand -hex 32
```

Edit `.env` and replace the example values with the generated secrets:

```dotenv
POSTGRES_PASSWORD=YOUR_RANDOM_DATABASE_PASSWORD
SENTINEL_READ_TOKEN=YOUR_RANDOM_READ_TOKEN
```

Protect the local configuration:

```bash
chmod 600 .env
```

Never commit `.env` or authentication tokens to Git.

### 2. Start PostgreSQL and the Backend

```bash
docker compose up -d --build
```

Check the containers:

```bash
docker compose ps
```

Check the backend logs:

```bash
docker compose logs --tail=50 backend
```

Verify the health endpoint:

```bash
curl http://127.0.0.1:8080/healthz
```

Expected response when the backend and database are healthy:

```json
{
  "status": "ok"
}
```

The backend automatically runs the initial SQL migration during container startup.

Default local ports:

| Service | Host address |
|---|---|
| Backend API | `127.0.0.1:8080` |
| PostgreSQL | `127.0.0.1:5433` |

These ports are bound to the host loopback interface in the development Compose configuration.

### 3. Register an Agent

Create a stable agent identifier and a random token:

```bash
export SENTINEL_AGENT_ID="server-a"
export SENTINEL_AGENT_TOKEN="$(openssl rand -hex 32)"
```

Register the agent:

```bash
docker compose exec \
  -e SENTINEL_AGENT_ID="$SENTINEL_AGENT_ID" \
  -e SENTINEL_AGENT_TOKEN="$SENTINEL_AGENT_TOKEN" \
  backend sentinel-server register-agent
```

Expected output:

```text
registered agent: server-a
```

Keep the generated token securely. Registering the same ID with a different token rotates its stored token hash.

### 4. Start the Agent

Configure the backend address:

```bash
export SENTINEL_BACKEND_URL="http://127.0.0.1:8080"
```

Start collecting and sending metrics:

```bash
./bin/sentinel-agent \
  --id server-a \
  --interval 10s \
  --path /
```

The agent collects a snapshot, sends it to the backend, and repeats until stopped.

For remote Linux servers, use HTTPS or a secure tunnel. Plain HTTP is accepted by the agent only for loopback destinations.

## REST API

The backend exposes the following endpoints:

| Method | Endpoint | Authentication |
|---|---|---|
| `GET` | `/healthz` | None |
| `POST` | `/api/v1/metrics` | Agent Bearer Token |
| `GET` | `/api/v1/servers` | Read Bearer Token |
| `GET` | `/api/v1/servers/{id}/latest` | Read Bearer Token |
| `GET` | `/api/v1/servers/{id}/metrics` | Read Bearer Token |

### Query Registered Servers

Load your trusted local `.env` file into the shell:

```bash
set -a
. ./.env
set +a
```

Then:

```bash
curl \
  -H "Authorization: Bearer $SENTINEL_READ_TOKEN" \
  http://127.0.0.1:8080/api/v1/servers
```

### Query the Latest Snapshot

```bash
curl \
  -H "Authorization: Bearer $SENTINEL_READ_TOKEN" \
  http://127.0.0.1:8080/api/v1/servers/server-a/latest
```

### Query Historical Metrics

```bash
curl \
  -H "Authorization: Bearer $SENTINEL_READ_TOKEN" \
  "http://127.0.0.1:8080/api/v1/servers/server-a/metrics?limit=20"
```

Historical queries support `from`, `to`, `limit`, and `offset` parameters.

- `from` and `to`: RFC3339 timestamps.
- `limit`: between 1 and 100.
- `offset`: between 0 and 10000.
- Default time range: the previous hour.

**API compatibility note:** The initial v4.0.0 ingestion contract currently serializes the snapshot field as `snapshop` rather than `snapshot`. This typo should be corrected with a backward-compatible API change before treating the JSON contract as stable.

## Data Storage

PostgreSQL uses three tables:

| Table | Description |
|---|---|
| `agents` | Agent identifiers, token hashes, and last-seen timestamps |
| `metric_snapshots` | Timestamped JSONB monitoring snapshots |
| `network_metrics` | Network interface counters and rates |

Each `(agent_id, sampled_at)` combination is unique.

Duplicate submissions do not create an additional snapshot record.

The database repository uses transactions to store snapshots and their network measurements consistently.

## Testing

Run Go formatting and static checks:

```bash
go fmt ./...
go vet ./...
```

Run unit tests:

```bash
go test ./...
```

Run the Race Detector:

```bash
go test -race ./...
```

### PostgreSQL Integration Tests

Start the local database first:

```bash
docker compose up -d db
```

Load the trusted `.env` file:

```bash
set -a
. ./.env
set +a
```

Configure the test database:

```bash
export SENTINEL_TEST_DATABASE_URL="postgres://sentinel:${POSTGRES_PASSWORD}@127.0.0.1:5433/sentinel?sslmode=disable"
```

Then run:

```bash
go test ./internal/store \
  -run TestPostgresIntegration \
  -v
```

Use a dedicated development/test database, never a production database.

Without `SENTINEL_TEST_DATABASE_URL`, the PostgreSQL integration test is skipped.

GitHub Actions also defines a PostgreSQL service for integration testing and builds the three executables.

## Running as a systemd Service

A systemd unit is included at:

```text
deploy/systemd/sentinel.service
```

This service runs the **local `sentinel watch` command**, not the V4 centralized agent.

Build and install the CLI:

```bash
go build -o bin/sentinel ./cmd/sentinel
sudo install -m 755 bin/sentinel /usr/local/bin/sentinel
```

Install the service:

```bash
sudo install -m 644 \
  deploy/systemd/sentinel.service \
  /etc/systemd/system/sentinel.service
```

Enable and start it:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now sentinel
```

Inspect its status and logs:

```bash
sudo systemctl status sentinel
sudo journalctl -u sentinel -f
```

Inspect the unit file before installing it on a server. It configures resource thresholds and JSONL history logging.

## Security Considerations

Sentinel includes basic security mechanisms, but the included deployment configuration is not a production security baseline.

- Use random, high-entropy agent tokens.
- Keep secrets out of Git and public logs.
- Protect remote agent traffic with HTTPS or a secure tunnel.
- Do not expose the development PostgreSQL port publicly.
- Limit access to the metrics read token.
- Review filesystem permissions and service settings.
- Apply appropriate authentication, TLS termination, network restrictions, and monitoring for real deployments.

## Known Limitations

- Linux-specific monitoring collectors.
- No persistent offline delivery queue for agents.
- No automatic PostgreSQL retention or metrics downsampling.
- No version-tracked database migration framework.
- No full centralized web dashboard.
- No automatic rotation of local JSONL history files.
- Webhook deduplication state is not persisted across restarts.
- No per-user authorization model for the read API.
- The V4.0.0 JSON ingestion contract contains the `snapshop` field-name typo described above.
- The standalone CLI still reports its own earlier version string.

This project is suitable for learning, experimentation, and development environments. Additional hardening and operational testing are required before production deployment.

## Development Roadmap

Potential future improvements include:

- Persistent offline buffering for agents.
- Versioned database migrations.
- Database retention and aggregation.
- Improved API authentication and authorization.
- Centralized monitoring dashboard.
- Observability and deployment improvements.
- Additional integration and reliability tests.

## Releases

Version history and source archives are available on the [GitHub Releases page](https://github.com/HamedTl/server-monitoring-cli/releases).

Current V4 release: [Sentinel v4.0.0](https://github.com/HamedTl/server-monitoring-cli/releases/tag/v4.0.0).

## Author

**HamedTl**

GitHub: [@HamedTl](https://github.com/HamedTl)

---

**Sentinel** — Exploring Linux monitoring and backend engineering with Go.