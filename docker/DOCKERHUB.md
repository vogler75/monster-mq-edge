<!-- Short Description (Headline, <= 100 chars):
Lightweight Go MQTT 3.1.1/5.0 edge broker with embedded dashboard, GraphQL/REST API & bridges.
-->

# MonsterMQ Edge

**MonsterMQ Edge** is a lightweight, native single-binary MQTT broker written in Go for edge devices such as Raspberry Pi, industrial gateways, and containers. It shares the GraphQL API contract and database schemas with [MonsterMQ Core](https://github.com/vogler75/monster-mq).

## Highlights

- **MQTT 3.1 / 3.1.1 / 5.0** — TCP, WebSocket, TLS (mTLS), and WSS listeners.
- **Embedded Web Dashboard** — served directly at `/` on the HTTP/HTTPS port.
- **GraphQL & REST APIs** — real-time GraphQL subscriptions, REST publish/read/history/SSE endpoints, and offline OpenAPI docs at `/api/v1/docs`.
- **Flexible Storage** — pure-Go SQLite (default, zero external dependencies), PostgreSQL, MongoDB, plus CrateDB / QuestDB for archive history.
- **Industrial & Edge Bridges** — MQTT-to-MQTT (v3.1.1 & v5), Kafka client & protocol server, WinCC Unified, WinCC OA, RTSP/HTTP/WS/USB (V4L2) camera snapshots, NATS, and Redis server.
- **PeerLink** — pull-based in-memory broker-to-broker replication with optional interest routing.
- **Observability & Security** — Prometheus `/metrics` & PromQL API for Grafana, bcrypt users & ACLs, and shared TLS/mTLS configuration.
- **Multi-Arch** — `linux/amd64`, `linux/arm64`, and `linux/arm/v7`.

## Quick Start

```bash
mkdir -p ./monstermq-data

docker run --rm -d \
  --name monstermq-edge \
  -p 1883:1883 \
  -p 1884:1884 \
  -p 4000:4000 \
  -p 4443:4443 \
  -v "$(pwd)/monstermq-data:/cfg-data" \
  rocworks/monstermq-edge:latest
```

Once running:
- **Dashboard**: `http://localhost:4000/` (HTTPS: `https://localhost:4443/`)
- **GraphQL**: `http://localhost:4000/graphql`
- **REST API docs**: `http://localhost:4000/api/v1/docs`
- **MQTT**: `mqtt://localhost:1883` / `ws://localhost:1884/mqtt`

## Docker Compose

```yaml
services:
  monstermq-edge:
    image: rocworks/monstermq-edge:latest
    container_name: monstermq-edge
    restart: unless-stopped
    ports:
      - "1883:1883"   # MQTT TCP
      - "1884:1884"   # MQTT WebSocket
      - "4000:4000"   # Dashboard, GraphQL & REST (HTTP)
      - "4443:4443"   # Dashboard, GraphQL & REST (HTTPS)
      # - "8883:8883" # MQTT TLS (when TCPS is enabled)
      # - "8884:8884" # MQTT WSS (when WSS is enabled)
    volumes:
      - ./data:/cfg-data
    # Optional: pass a USB camera for v4l2:// streams (Linux only)
    # devices:
    #   - /dev/video0:/dev/video0
```

## Configuration & Persistence

- Mount a host directory to `/cfg-data` to persist the SQLite database (`/cfg-data/monstermq.db`), HMI assets, and TLS certificates.
- To customize settings, place your own `config.yaml` in `/cfg-data/config.yaml` (if present, it overrides the bundled `/etc/monstermq/config.yaml`).
- Configure TLS certificates once in the top-level `SSL:` section (`KeyStorePath` and `KeyPath`); `TCPS`, `WSS`, and `GraphQL` HTTPS all inherit it automatically. GraphQL HTTPS auto-generates a self-signed certificate if missing.

## Ports

| Port | Purpose |
|------|---------|
| `1883` | MQTT over TCP |
| `1884` | MQTT over WebSocket |
| `4000` | Dashboard, GraphQL & REST API (HTTP) |
| `4443` | Dashboard, GraphQL & REST API (HTTPS) |
| `8883` | MQTT over TLS (when `TCPS.Enabled: true`) |
| `8884` | MQTT over WSS (when `WSS.Enabled: true`) |

## Tags

- `latest` — latest stable release
- `<version>` — pinned release (e.g. `1.2.3`)
- `testing` — preview build from `main`

## Links

- **Source & Documentation**: [github.com/vogler75/monster-mq-edge](https://github.com/vogler75/monster-mq-edge)
- **MonsterMQ Core**: [github.com/vogler75/monster-mq](https://github.com/vogler75/monster-mq)
- **License**: Apache 2.0
