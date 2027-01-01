# 03 Configuration

## Backend

`app/backend/configs/server.yaml` (and `migrate.yaml`), merged with `server.<env>.yaml` for the environment (`server.local.yaml` for `go run`; the images are built with `production`). Every value is a `${VAR:default}` placeholder: an environment variable overrides it (Kubernetes: the `backend-config` ConfigMap and `backend-secret` Secret).

| Variable | Default | Description |
|---|---|---|
| `HTTP_SERVER_PORT` | `8080` | Gin HTTP server port |
| `HTTP_CORS_ENABLED` | `true` (local) | Enable CORS middleware |
| `HTTP_CORS_ALLOW_ORIGINS` | — | Comma-separated allowed origins |
| `REALTIME_TRANSPORT` | `webtransport` | Realtime transport: `webtransport` or `websocket` (one per service) |
| `REALTIME_WEBTRANSPORT_PORT` | `8443` | WebTransport (QUIC/UDP) listener port |
| `REALTIME_WEBTRANSPORT_PATH` | `/webtransport` | WebTransport endpoint path |
| `REALTIME_WEBTRANSPORT_USE_SELF_CERT` | `false` | Generate a self-signed certificate instead of loading files |
| `REALTIME_WEBTRANSPORT_CERT_FILE` / `_KEY_FILE` | `/certs/tls.crt` / `/certs/tls.key` | TLS certificate/key paths |
| `REALTIME_WEBSOCKET_PORT` / `_PATH` | `8081` / `/ws` | WebSocket listener (separate from the HTTP server) |
| `REALTIME_BROKER_DRIVER` | `nats` | Cross-node pub/sub: `local` (single node), `redis`, `nats` |
| `REALTIME_PRESENCE_DRIVER` | `redis` | Online/group membership store: `local` (single node), `redis` |
| `REALTIME_BROKER_NATS_*` | `ACTIVE=false` | Dedicated NATS connection for the broker (same fields as `MQ_NATS_*`); inactive = shared connection |
| `REALTIME_BROKER_REDIS_*` / `REALTIME_PRESENCE_REDIS_*` | `ACTIVE=false` | Dedicated Redis connection for the broker / presence (same fields as `DB_REDIS_*`); inactive = shared connection |
| `REALTIME_SESSION_*` | see `server.yaml` | Send/datagram queue sizes, max streams, handshake/close timeouts |
| `MQ_NATS_URLS` | `nats://nats:4222` | Comma-separated NATS server URLs |
| `MQ_NATS_*` | see `server.yaml` | NATS auth and reconnect settings |
| `DB_MYSQL_*` | see `server.yaml` | MySQL connection & pool settings |
| `DB_MONGODB_*` | see `server.yaml` | MongoDB connection settings |
| `DB_REDIS_*` | see `server.yaml` | Redis connection settings (single/cluster/sentinel) |
| `LOG_LEVEL` | `info` | Zap log level |

The realtime framework (hub, sessions, broker, presence, streams) is described in [app/backend/internal/frameworks/realtime/README.md](../app/backend/internal/frameworks/realtime/README.md) ([繁體中文](../app/backend/internal/frameworks/realtime/README.zh-TW.md)).

## Frontend

At build time from `app/frontend/.env*` (`.env.development` for `npm run dev`, `.env.production` for the image). The image's nginx writes `config.js` from the container's environment at its start (`API_BASE_URL`, `WEBTRANSPORT_ENDPOINT`, `WEBTRANSPORT_USE_CERT_HASH`, `WEBTRANSPORT_CERT_HASH`), which takes precedence: Kubernetes sets them from the `frontend-config` ConfigMap, compose in `app/compose/web.yaml`.

| Variable | Description |
|---|---|
| `VITE_WEBTRANSPORT_ENDPOINT` | Full WebTransport URL (e.g. `https://wt.webtransport-demo.thorlinlab.cc:8443/webtransport`) |
| `VITE_API_BASE_URL` | Base URL for REST calls to the backend |
| `VITE_WEBTRANSPORT_USE_CERT_HASH` | Trust the server certificate by its hash instead of a CA (development only) |
| `VITE_WEBTRANSPORT_CERT_HASH` | The certificate hash to pin, when the above is enabled |

## The root `.env`

Task loads it (`dotenv`) and hands the values to compose, `go run` and kubectl. Copy `.env.example`; every value is optional for compose, which has development defaults.

| Variable | Used by |
|---|---|
| `MYSQL_ROOT_PASSWORD`, `MONGO_ROOT_USERNAME`, `MONGO_ROOT_PASSWORD`, `REDIS_PASSWORD` | compose and `task backend:run*` |
| `MYSQL_HOST_PORT`, `REDIS_HOST_PORT`, `NATS_HOST_PORT` | `task docker:forward` and `task backend:run*` |
| `K8S_DOMAIN`, `K8S_DNS_ZONE`, `DNS_API_TOKEN` | `task k8s:*` ([02-kubernetes.md](02-kubernetes.md#domains)) |
| `DOCKERHUB_PAT` | `task k8s:*`: the image pull secret (optional, read-only) |
| `DOCKERHUB_PUSH_TOKEN`, `COSIGN_PASS` | `task release:secrets` ([04-ci-and-releases.md](04-ci-and-releases.md#secrets)) |
