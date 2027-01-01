# WebTransport Chat Demo

A real-time chat room demo built on **WebTransport (HTTP/3 + QUIC)**, with a Go backend and a React (TypeScript) frontend. It demonstrates a full local-development-to-Kubernetes workflow, including a custom binary wire protocol, Gateway API (Envoy Gateway) UDP/HTTP routing, and automated TLS via cert-manager + Cloudflare DNS-01.

## Features

- **Real-time messaging** over WebTransport — join a room and chat with other connected users with low latency.
- **Presence / member list** — see who else is currently in the room (join/leave events broadcast to all members).
- **Chat history** — new members fetch prior messages in the room on join; history is persisted in MongoDB.
- **Custom binary protocol** — a lightweight framed message protocol (header + opcode + msgpack payload) shared between the Go server and the TypeScript client, supporting hello/ping-pong, chat, join/leave, member list, and room info messages.
- **Reconnect & heartbeat** — the frontend client automatically reconnects and keeps the session alive with ping/pong.
- **Dependency-injected backend** — Go backend wired with [google/wire], layered as `handler -> service -> dao`, backed by MySQL (relational data), MongoDB (chat messages), and Redis (cache).
- **Two deployment paths** — run directly on your machine (`go run` / `npm run dev`) or deploy the full stack to Kubernetes with Kustomize + Envoy Gateway.

## Tech Stack

| Layer         | Technology |
|---------------|------------|
| Transport     | WebTransport over HTTP/3 (QUIC), via [quic-go](https://github.com/quic-go/quic-go) & [webtransport-go](https://github.com/quic-go/webtransport-go) |
| Backend       | Go, Gin (HTTP), Wire (DI), GORM (MySQL), MongoDB Go Driver, go-redis, Viper (config) |
| Frontend      | React 19, TypeScript, Vite, Zustand (state), TanStack Query, msgpack |
| Data stores   | MySQL, MongoDB, Redis |
| Containers    | Docker, Docker Compose |
| Orchestration | Kubernetes, Kustomize, Envoy Gateway (Gateway API), cert-manager |
| DNS / TLS     | Cloudflare (DNS-01 challenge) |
| Task runner   | [Task](https://taskfile.dev/) (`taskfile.yaml`) |

## Prerequisites

### Required for local development

- **Go** `1.26.0+`
- **Node.js** `22+` and **npm**
- **[Task](https://taskfile.dev/installation/)** `3.x` — used to run all project commands (`taskfile.yaml`)
- **[wire](https://github.com/google/wire)** — installed automatically by Task via `task backend:wire:ensure`
- **Docker** & **Docker Compose** — for running the full stack in containers, or running MySQL / MongoDB / Redis locally
- A modern browser with WebTransport support (Chrome / Edge 97+)

### Additional for local HTTPS certificates

WebTransport requires a valid (or trusted) TLS certificate even for local development.

- ~~**[mkcert](https://github.com/FiloSottile/mkcert)** — to generate a locally-trusted certificate, or~~
- set `WEBTRANSPORT_USE_SELF_CERT=true` (backend) to use a generated self-signed certificate and `VITE_WEBTRANSPORT_USE_CERT_HASH=true` (frontend) so the browser pins the cert hash instead of validating a CA chain

### Required for Kubernetes deployment

- A running Kubernetes cluster (e.g. Docker Desktop, kind, k3d, or a cloud cluster) with `kubectl` configured
- **[Helm](https://helm.sh/)** `3.x`
- **[Kustomize](https://kustomize.io/)** (bundled with `kubectl apply -k`)
- **[Envoy Gateway](https://gateway.envoyproxy.io/)** — installed via Task (`task envoy:install`), provides the Gateway API implementation with HTTP + UDP listeners
- **[cert-manager](https://cert-manager.io/)** `v1.21+` — installed via Task (`task cert:install`), issues TLS certificates via Let's Encrypt
- **A Cloudflare account and API token** — used by cert-manager's DNS-01 solver to issue certificates in the `thorlinlab.cc` zone (see [Cloudflare setup](#cloudflare-setup) below)
- MongoDB Kubernetes Operator and Redis Operator (Helm-based) — installed via Task, used by the `data` overlay for local/dev data stores

## Directory Structure

```
webtransport_demo/
├── taskfile.yaml                 # Root Task entrypoint, includes all sub-taskfiles
├── app/
│   ├── docker-compose.yaml       # Local full-stack compose (backend, migrator, frontend)
│   ├── backend/                  # Go WebTransport chat server
│   │   ├── cmd/
│   │   │   ├── server/           # main.go + wire.go for the API/WebTransport server
│   │   │   └── migrate/          # main.go + wire.go for DB migrations (GORM + MongoDB)
│   │   ├── configs/               # server.yaml / migrate.yaml (+ .local variants)
│   │   ├── internal/
│   │   │   ├── frameworks/       # config, db, errorx, coroutine, logger helpers
│   │   │   ├── model/             # domain models & entities
│   │   │   ├── dao/               # data access (chatd, userd)
│   │   │   ├── service/           # business logic (auths, chats, users)
│   │   │   ├── handler/           # WebTransport/HTTP request handlers
│   │   │   ├── middleware/        # error reply middleware, etc.
│   │   │   ├── protocol/          # opcode definitions shared with the client protocol
│   │   │   └── server/
│   │   │       ├── wts/           # WebTransport server, hub, room, framing, protocol
│   │   │       └── https/         # Gin HTTP server & router (health checks, REST)
│   │   ├── Dockerfile.server
│   │   └── Dockerfile.migrate
│   └── frontend/                 # React + TypeScript chat client
│       ├── src/
│       │   ├── transport/         # WebTransport/HTTP transport implementations
│       │   ├── protocol/          # binary frame encode/decode (mirrors backend opcodes)
│       │   ├── providers/hooks/   # ChatProvider, use-chat hook
│       │   ├── services/          # chat, heartbeat, reconnect, welcome services
│       │   ├── components/        # chat, connection, layout, common UI components
│       │   └── pages/             # ChatPage, DashboardPage, SettingsPage
│       └── Dockerfile
├── deploy/                       # Kubernetes manifests (Kustomize)
│   ├── bootstrap/                # ClusterIssuer (Let's Encrypt + Cloudflare DNS-01) & Certificate
│   ├── data/                     # MySQL / MongoDB / Redis (base + local overlay via operators)
│   ├── migration/                # The migration Job (gorm + mongodb), re-run on each apply
│   └── app/                      # backend & frontend Deployments/Services + Gateway/HTTPRoute/UDPRoute
└── resources/
    ├── taskfiles/                # backend, frontend, docker, k8s, envoy, cert-manager, operators, sigstore, cosign
    ├── mongodb-operator/         # MongoDB operator Helm values
    └── redis-operator/           # Redis Operator Helm values
```

`app/docker-compose.yaml` includes `app/compose/infra.yaml` (MySQL, MongoDB, Redis, NATS), `backend.yaml` (migration + server) and `web.yaml` (frontend).

## Quick Start — Run Locally (`go run` / `npm run dev`)

This runs the backend and frontend directly on your machine, against the data stores of the Docker Compose stack.

1. **Install dependencies**

   ```bash
   task frontend:install
   ```

2. **Start the data stores** and forward them to `127.0.0.1` on the ports `configs/*.local.yaml` expect (3306, 27017, 6379, 4222):

   ```bash
   task docker:infra
   task docker:forward     # stop with task docker:forward:stop
   ```

   MongoDB runs as the one-member replica set `rs0`, whose member is named `mongo:27017`: add `127.0.0.1 mongo` to your hosts file so the driver on your machine reaches it.

   The backend reads `app/backend/configs/server.local.yaml` for local runs. The `backend:run*` tasks pass the compose passwords and database name (`demo`); override any value with environment variables (see the `${VAR:default}` placeholders), or via the root `.env` (loaded by Task's `dotenv`, see `.env.example`).

3. **Run database migrations**

   ```bash
   task backend:run:migrate
   ```

4. **Run the backend** (this also (re)generates Wire dependency-injection code automatically)

   ```bash
   task backend:run:server
   ```

   The API listens on `:8080` (HTTP) and the WebTransport endpoint on `:8443/udp` (self-signed cert by default in local config).

5. **Run the frontend**

   ```bash
   task frontend:dev
   ```

   Vite serves the app on `http://localhost:5173`. The frontend connects to `https://localhost:8443/webtransport` by default (see `app/frontend/.env.development`).

6. Open the app in a WebTransport-capable browser, enter a display name and room, and start chatting. Open a second browser/tab to see the member list and messages update in real time.

> Note: When using a self-signed certificate, the frontend must trust the server's certificate hash (`VITE_WEBTRANSPORT_USE_CERT_HASH=true`) — Chrome-based browsers use this to allow untrusted certs for WebTransport in development. ~~For a fully trusted local certificate instead, generate one with `mkcert` and point `REALTIME_WEBTRANSPORT_CERT_FILE` / `REALTIME_WEBTRANSPORT_KEY_FILE` at it.~~

### Alternative: Run with Docker Compose

Everything in containers: MySQL, MongoDB, Redis, NATS, the migration, the backend and the frontend.

```bash
task docker:up      # build the images, then start everything (waits until healthy)
task docker:ps      # show the containers
task docker:logs    # follow logs, e.g. task docker:logs -- backend-server
task docker:migrate # run the migration again
task docker:down    # stop everything (keeps the data)
task docker:reset   # stop and delete the data volumes
task docker:clean   # remove everything at once: containers, data, port-forwards, images
```

This exposes the backend on `8080` (HTTP) and `8443/udp` (WebTransport), and the frontend on `http://localhost:5173`. The data stores publish no ports; use `task docker:mysql`, `task docker:mongo`, `task docker:redis` for a shell, or `task docker:forward`. Development passwords default to the values in `.env.example`.

## Deploying to Kubernetes

The `k8s` task family (`resources/taskfiles/k8s.yaml`) applies four Kustomize layers in order: **bootstrap** (TLS) → **data** (MySQL/MongoDB/Redis/NATS) → **migration** (schema/data setup) → **app** (backend/frontend/Gateway routing).

Everything of the project lives in the **`webtransport-demo`** namespace; its cluster-scoped objects (ClusterIssuers, GatewayClass, ClusterImagePolicy) carry the `webtransport-demo` prefix. cert-manager and Envoy Gateway are shared cluster add-ons in their own namespaces; redis-operator and the sigstore policy-controller run in theirs, the MongoDB operator in `webtransport-demo`. Chart versions are pinned in the taskfiles.

> Docker Desktop publishes the Gateway's LoadBalancer on the host (`443/tcp`, `443/udp`, `8443/udp`), the ports the Docker Compose stack publishes too (`8443/udp`): stop the compose stack (`task docker:down`) before `task k8s:apply`, or the Gateway gets no address (`Programmed=False`).

### Cloudflare setup

The services are `https://<service>.<K8S_DOMAIN>`: `wt` (WebTransport), `api` and `app`. One wildcard certificate `*.<K8S_DOMAIN>` covers them all, issued by cert-manager using a Let's Encrypt `ClusterIssuer` with a **Cloudflare DNS-01** solver in the zone `K8S_DNS_ZONE`.

| Variable (`.env`) | Default | |
|---|---|---|
| `K8S_DOMAIN` | `webtransport-demo.thorlinlab.cc` | the services' domain: `api.webtransport-demo.thorlinlab.cc`, … |
| `K8S_DNS_ZONE` | `thorlinlab.cc` | the Cloudflare zone `K8S_DOMAIN` is in |

The overlays hold the placeholders `K8S_DOMAIN` and `K8S_DNS_ZONE` (`deploy/bootstrap/overlays/local`, `deploy/app/overlays/local`); `task k8s:apply` puts the values in their place. You'll need:

1. A Cloudflare API token with `Zone:DNS:Edit` permission for your zone.
2. Export it before running the bootstrap task (or place it in a root `.env` file, which Task loads automatically):

   ```bash
   export DNS_API_TOKEN="<your-cloudflare-api-token>"
   ```

3. cert-manager will create the corresponding Kubernetes secret for you:

   ```bash
   task cert:apitoken   # creates the cloudflare-api-token secret in the cert-manager namespace
   ```

To use your own domain, set `K8S_DOMAIN` and `K8S_DNS_ZONE` in `.env` (and `app/frontend/.env.production`, the built-in fallback of the frontend image; the pods get theirs from `frontend-config`).

### Deploy everything

```bash
task k8s:apply                     # trusted certificate from Let's Encrypt production (the default)
task k8s:apply ISSUER=staging      # an untrusted one from Let's Encrypt staging
```

The certificate's issuer:

| `ISSUER` | Overlay | Browsers trust it | Limits |
|---|---|---|---|
| `production` (default) | `deploy/bootstrap/overlays/local-production` | yes | 5 certificates a week for the same names |
| `staging` | `deploy/bootstrap/overlays/local` | no | none to worry about |

WebTransport needs production: with staging the pages and the API work (after the browser warning), but the WebTransport connection fails. Over QUIC the browser accepts no certificate it does not trust, and the certificate-hash way around it (`serverCertificateHashes`, the frontend's `/cert`, which the compose stack's self-signed certificate uses) takes only certificates valid for at most 14 days, where Let's Encrypt's are valid for longer. Staging suits trying the deployment out without using up production's limit. Changing `ISSUER` makes cert-manager issue the certificate again, and `k8s:apply` waits until it is.

This will, in order, waiting until each step is ready:
1. Install the sigstore policy-controller and cert-manager (if missing), create the namespace and the image pull secret (from `DOCKERHUB_PAT`, if set), apply the `ClusterIssuer`s + `Certificate` (from the `ISSUER`) and wait until it is issued (bootstrap).
2. Install the Redis Operator / MongoDB operator and apply the MySQL/MongoDB/Redis/NATS manifests (data).
3. Run the migration Job (a new one each time) and wait until it completes.
4. Install Envoy Gateway (if missing) and deploy the `backend` / `frontend` Deployments, Services, `Gateway`, `HTTPRoute`s and `UDPRoute` (app).

Useful variants (`env=<overlay>` picks another overlay than `local`):

```bash
task k8s:apply:bootstrap ISSUER=staging      # only the certificate (and the rest of bootstrap)
task k8s:apply:data
task k8s:apply:migration IMAGE_TAG=v1.2.3   # MIGRATION_TAG for the migration alone
task k8s:apply:app
task k8s:upgrade                   # apply, then restart the apps on the new latest images

task k8s:status                    # what runs in the namespace
task k8s:hosts                     # the hosts file line for the services
task k8s:logs                      # follow the backend pods' logs
task k8s:restart                   # rolling restart backend + frontend
task k8s:delete                    # remove the project but its data (PVCs) and certificate
task k8s:delete:all                # remove everything the project installed, data included
task k8s:delete:all ADDONS=true    # ... and the shared cert-manager and Envoy Gateway too
task k8s:delete:legacy             # once: remove a deployment of the old layout (see below)
```

### Upgrading from the old layout

Earlier versions deployed into the namespace named after the overlay (`env=local`: namespace `local`), with the cluster-scoped objects `GatewayClass envoy-gateway`, `ClusterIssuer letsencrypt-dns-staging` / `letsencrypt-dns-production` and `ClusterImagePolicy demo-image-policy`. A cluster that still runs it needs that deployment removed once before `task k8s:apply`: its Gateway holds the host ports (the new Gateway stays `Programmed=False`), and its MongoDB operator's cluster roles stop the new one from installing.

```bash
task k8s:delete:legacy                  # namespace local; LEGACY_NS=<name> for another
task k8s:apply
```

`k8s:delete:legacy` deletes that namespace **with its data** (PVCs). To keep the old data, back it up first (e.g. `kubectl exec` with `mysqldump` / `mongodump`).

### Networking overview

- **Gateway** (`deploy/app/base/gateway/gateway.yaml`) exposes:
  - an **HTTPS** listener on `443` for `*.<K8S_DOMAIN>`, terminating TLS with the cert-manager–issued certificate.
  - a **UDP** listener on `8443` dedicated to WebTransport/QUIC traffic.
- **HTTPRoute**s route `api.<K8S_DOMAIN>/api/*` → `backend:8080` and `app.<K8S_DOMAIN>/app/*` → `frontend:80`.
- WebTransport connects to `https://wt.<K8S_DOMAIN>:8443/webtransport`.
- **UDPRoute** routes WebTransport UDP traffic → `backend:8443`.

### Local domain testing

The names are not in public DNS: point them at the cluster in your hosts file (Docker Desktop serves the Gateway on `127.0.0.1`; the hosts file has no wildcards, so each service gets its name). `task k8s:hosts` prints the line:

```
127.0.0.1 wt.webtransport-demo.thorlinlab.cc api.webtransport-demo.thorlinlab.cc app.webtransport-demo.thorlinlab.cc
```

Then verify (add `-k` with the staging certificate):

```bash
curl https://api.webtransport-demo.thorlinlab.cc/api/healthz
```

and open `https://app.webtransport-demo.thorlinlab.cc/app/` in a browser to use the chat UI end-to-end against the cluster.

## Configuration Reference

### Backend (`app/backend/configs/server*.yaml`, overridable via env vars)

| Variable | Default | Description |
|---|---|---|
| `HTTP_SERVER_PORT` | `8080` | Gin HTTP server port |
| `HTTP_CORS_ENABLED` | `true` (local) | Enable CORS middleware |
| `HTTP_CORS_ALLOW_ORIGINS` | — | Comma-separated allowed origins |
| `REALTIME_TRANSPORT` | `webtransport` | Realtime transport: `webtransport` or `websocket` (one per service) |
| `REALTIME_WEBTRANSPORT_PORT` | `8443` | WebTransport (QUIC/UDP) listener port |
| `REALTIME_WEBTRANSPORT_PATH` | `/webtransport` | WebTransport endpoint path |
| `REALTIME_WEBTRANSPORT_USE_SELF_CERT` | `false` | Generate a self-signed cert instead of loading files |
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

### Frontend (`app/frontend/.env*`)

| Variable | Description |
|---|---|
| `VITE_WEBTRANSPORT_ENDPOINT` | Full WebTransport URL (e.g. `https://wt.webtransport-demo.thorlinlab.cc:8443/webtransport`) |
| `VITE_API_BASE_URL` | Base URL for REST calls to the backend |
| `VITE_WEBTRANSPORT_USE_CERT_HASH` | Trust server cert by hash instead of CA validation (dev only) |
| `VITE_WEBTRANSPORT_CERT_HASH` | The certificate hash to pin, when the above is enabled |

## Testing

- **Backend unit tests**: `task backend:test` (runs `go test ./...`)
- **CI**: every pull request runs the checks of `ci.yml` (see [CI and Releases](#ci-and-releases))
- **Local end-to-end**: run the backend + frontend as described in [Quick Start](#quick-start--run-locally-go-run--npm-run-dev), open two browser sessions in the same room, and confirm messages, join/leave events, and chat history all sync correctly.
- **Health checks**: the backend exposes `/healthz` (liveness) and `/readyz` (readiness), used by both local `curl` checks and the Kubernetes probes in `deploy/app/base/backend/deployment.yaml`.

## CI and Releases

GitHub Actions (`.github/workflows/`):

| Workflow | When | What |
|---|---|---|
| `ci.yml` | pull requests and pushes to `main` that change `app/`, the task files or the workflow | **backend**: `go mod tidy` check, wire, build, vet, tests with `-race` (the Redis/NATS/MongoDB integration tests through testcontainers); **frontend**: lint, build (type check); **e2e**: the compose stack built from the commit (`task docker:up`) and smoke checks (health, readiness, the frontend, `config.js`, the migration's tables). Only the parts that changed run |
| `release.yml` | a `v*` tag pushed | every `ci.yml` check on the tagged commit, then the **tested** images to Docker Hub as `thorlin/<image>:<tag>` (the images are named `<project>-<service>`: `webtransport-demo-backend-server`, `webtransport-demo-backend-migrate`, `webtransport-demo-frontend`), signed with cosign (the ClusterImagePolicy admits only signed images), `:latest` moved when the tag is the newest release (not a pre-release such as `v1.2.3-rc.1`), and the GitHub release with generated notes |
| `claude-code-review.yml`, `claude.yml` | pull requests, `@claude` | Claude's code review (see [docs/github-actions-guide.md](docs/github-actions-guide.md)) |

Release from your machine (on `main`, with the commit pushed):

```bash
task release TAG=v1.2.3                 # tag, wait for release.yml, then k8s:upgrade IMAGE_TAG=v1.2.3
task release TAG=v1.3.0-rc.1            # a pre-release: :latest stays
task release TAG=v1.2.3 UPGRADE=false   # leave the local Kubernetes as it is
task k8s:upgrade IMAGE_TAG=v1.2.3       # deploy a published release later (or roll back to one)
```

Before it tags anything, `task release` checks: the tag is SemVer and new, the checkout is `main`, clean and at `origin/main`; `gh` is installed and signed in, its account may push to the repository and read its workflow runs and secrets; the repository has the secrets `release.yml` needs; `kubectl` reaches the namespace (unless `UPGRADE=false`). A failed `release.yml` keeps the tag: fix it and release the next version.

The repository secrets, once (needs admin access; prints no value):

```bash
task release:secrets   # DOCKERHUB_USERNAME, DOCKERHUB_TOKEN (DOCKERHUB_PUSH_TOKEN of .env), COSIGN_PRIVATE_KEY (cosign.key), COSIGN_PASSWORD (COSIGN_PASS of .env)
```

`task k8s:apply` / `k8s:upgrade` without `IMAGE_TAG` deploy `:latest`, the newest release.

## Useful Task Commands

```bash
task --list                # show every available task
task backend:tidy          # go mod tidy
task backend:build:server  # build backend binary
task frontend:build        # production frontend build
task frontend:format       # prettier format
task docker:ps             # show running compose containers
task envoy:status          # check Envoy Gateway pods/services
task cert:status           # check cert-manager pods/CRDs
```

## Screenshots

![Chat UI](docs/images/snapshot.png)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
