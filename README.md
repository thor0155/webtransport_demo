# WebTransport Chat Demo

A real-time chat room on **WebTransport (HTTP/3 + QUIC)**: a Go backend, a React (TypeScript) frontend, and the whole path from `go run` to a Kubernetes deployment with Envoy Gateway, cert-manager and signed images released by GitHub Actions.

| Part | What it is |
|---|---|
| **Backend** | Go: Gin (HTTP), Wire (DI), a realtime framework over WebTransport or WebSocket (hub, sessions, NATS broker, Redis presence); MySQL for users and rooms, MongoDB for messages |
| **Frontend** | React 19, TypeScript, Vite, Zustand, TanStack Query, msgpack |
| **Deployment** | Docker Compose; Kubernetes with Kustomize, Envoy Gateway (HTTPS and UDP for WebTransport), cert-manager (Let's Encrypt over Cloudflare DNS-01), the sigstore policy-controller (signed images only) |

| Feature | |
|---|---|
| Real-time messaging | join a room and chat over WebTransport |
| Presence | the room's members, join and leave events to everyone |
| History | a new member gets the room's earlier messages (MongoDB) |
| Binary protocol | framed messages (header, opcode, msgpack payload) shared by the Go server and the TypeScript client |
| Reconnect and heartbeat | the client reconnects by itself and keeps the session alive with ping/pong; a user's newest login wins |

Design and operations documents live in [docs/](docs/README.md), one file per topic.

## Prerequisites

- Go 1.26+, Node.js 22+, [Task](https://taskfile.dev/) 3.x, Docker with Compose
- A browser with WebTransport (Chrome / Edge)
- Kubernetes: Docker Desktop's cluster, `kubectl`, [Helm](https://helm.sh/) 3.x, a Cloudflare zone and API token ([docs/02-kubernetes.md](docs/02-kubernetes.md#prerequisites))

## Quick start

### A. Everything in containers

```bash
cp .env.example .env          # optional: development defaults are built in
task docker:up                # builds the images, then starts the data stores, the migration, the backend and the frontend
```

Open http://localhost:5173, enter a name and a room, and chat; a second tab shows the messages and members in real time.

### B. Data stores in containers, backend and frontend on your machine

```bash
task docker:infra && task docker:forward   # MySQL, MongoDB, Redis, NATS on 127.0.0.1 (add "127.0.0.1 mongo" to the hosts file)
task backend:run:migrate
task backend:run:server
task frontend:install && task frontend:dev
```

See [docs/01-local-development.md](docs/01-local-development.md).

### C. Kubernetes (local)

```bash
task docker:down              # the compose stack holds ports the Gateway needs
task k8s:apply                # certificate, data stores, migration, backend, frontend and Gateway (needs DNS_API_TOKEN in .env)
task k8s:hosts                # the hosts file line for the services
```

Then open https://app.webtransport-demo.thorlinlab.cc/app/. `ISSUER=staging` for a test certificate, `task k8s:delete` to remove it (the data stays). See [docs/02-kubernetes.md](docs/02-kubernetes.md).

### Tests

```bash
task backend:test             # go test ./... (Redis and NATS integration tests in testcontainers)
```

Every pull request runs CI: the backend's tests with `-race`, the frontend's lint and build, and the compose stack end to end. See [docs/04-ci-and-releases.md](docs/04-ci-and-releases.md).

### Release

```bash
task release TAG=v1.2.3       # from main: tag, wait for release.yml, then deploy it to the local Kubernetes
```

Pushing a `v*` tag runs every check, then pushes the tested images to Docker Hub (`thorlin/webtransport-demo-*`), signs them and creates the GitHub release. See [docs/04-ci-and-releases.md](docs/04-ci-and-releases.md#releases).

Run `task --list` for every task.

## Endpoints

| Endpoint | Compose / `go run` | Kubernetes |
|---|---|---|
| Frontend | http://localhost:5173 | https://app.webtransport-demo.thorlinlab.cc/app/ |
| Backend HTTP | http://localhost:8080 (`/healthz`, `/readyz`) | https://api.webtransport-demo.thorlinlab.cc/api |
| WebTransport | https://localhost:8443/webtransport (self-signed, pinned by hash) | https://wt.webtransport-demo.thorlinlab.cc:8443/webtransport |
| MySQL / MongoDB / Redis / NATS | `task docker:forward`: 127.0.0.1 3306 / 27017 / 6379 / 4222 | in the namespace `webtransport-demo` |

## Layout

```
app/
├── backend/                  Go module: cmd/{server,migrate}, configs/, internal/, Dockerfile.{server,migrate}
│   └── internal/
│       ├── frameworks/       config, db, logger, migrator, mq, realtime (see its README)
│       ├── handler/          HTTP and realtime handlers
│       ├── service/          auths, chats, users
│       ├── dao/              chatd (MongoDB), userd (MySQL)
│       └── server/https/     Gin server and router
├── frontend/                 React app: transport/, protocol/, providers/, services/, components/, pages/; nginx Dockerfile
├── compose/                  infra.yaml, backend.yaml, web.yaml: the stack's parts
└── docker-compose.yaml       includes them; profiles: infra, backend, web
deploy/                       Kubernetes (Kustomize): bootstrap, data, migration, app; namespace webtransport-demo
docs/                         design and operations, one file per topic
resources/taskfiles/          Task includes (backend, frontend, docker, k8s, the add-ons, cosign)
resources/{mongodb,redis}-operator/  the operators' Helm values
.github/workflows/            CI, release, Claude code review
taskfile.yaml                 entry point: task --list; task release
```

## Screenshots

![Chat UI](docs/images/snapshot.png)

## License

MIT, see [LICENSE](LICENSE).
