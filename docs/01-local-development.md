# 01 Local development

Two ways to run the project on your machine. Both use the data stores of the Docker Compose stack (MySQL, MongoDB, Redis, NATS).

## A. Everything in Docker Compose

```bash
task docker:up      # build the images, then start everything (waits until healthy)
task docker:ps      # show the containers
task docker:logs    # follow logs, e.g. task docker:logs -- backend-server
task docker:migrate # run the migration again
task docker:down    # stop everything (keeps the data)
task docker:reset   # stop and delete the data volumes
task docker:clean   # remove everything at once: containers, data, port-forwards, images
```

The backend listens on `8080` (HTTP) and `8443/udp` (WebTransport, self-signed certificate), the frontend on http://localhost:5173. The data stores publish no ports: `task docker:mysql`, `task docker:mongo` and `task docker:redis` open a shell, `task docker:forward` forwards them to `127.0.0.1`. Development passwords default to the values in `.env.example`.

`app/docker-compose.yaml` includes the stack's parts from `app/compose/`:

| File | Services | Profiles |
|---|---|---|
| `infra.yaml` | MySQL, MongoDB (replica set `rs0`), Redis, NATS | `infra`, `backend` |
| `backend.yaml` | the migration (`backend-migrate`), the server (`backend-server`) | `backend` |
| `web.yaml` | the frontend | `web` |

> Docker Desktop's Kubernetes publishes the Gateway on the host ports the compose stack uses too (`8443/udp`): the compose stack and the Kubernetes deployment cannot run at the same time. Stop one (`task docker:down`, or `task k8s:delete`) before starting the other.

## B. Data stores in Compose, backend and frontend on your machine

1. Install the frontend's dependencies:

   ```bash
   task frontend:install
   ```

2. Start the data stores and forward them to `127.0.0.1` on the ports `configs/*.local.yaml` expect (3306, 27017, 6379, 4222):

   ```bash
   task docker:infra
   task docker:forward     # stop with task docker:forward:stop
   ```

   MongoDB runs as the one-member replica set `rs0`, whose member is named `mongo:27017`: add `127.0.0.1 mongo` to your hosts file so the driver on your machine reaches it. Its port stays 27017; the others can move (`MYSQL_HOST_PORT`, `REDIS_HOST_PORT`, `NATS_HOST_PORT` in `.env`, which `task backend:run*` follows).

3. Run the migration, then the backend (it generates the Wire code first):

   ```bash
   task backend:run:migrate
   task backend:run:server
   ```

   The backend reads `app/backend/configs/server.local.yaml`. The `backend:run*` tasks pass the compose passwords and the database name (`demo`); override any value with environment variables (the `${VAR:default}` placeholders, see [03-configuration.md](03-configuration.md)) or the root `.env`.

4. Run the frontend:

   ```bash
   task frontend:dev
   ```

   Vite serves it on http://localhost:5173 and connects to `https://localhost:8443/webtransport` (`app/frontend/.env.development`).

5. Open the app in a WebTransport-capable browser (Chrome / Edge), enter a name and a room, and chat. A second tab shows the member list and the messages in real time.

## Certificates on your machine

WebTransport needs TLS even locally. The backend generates a self-signed certificate (`REALTIME_WEBTRANSPORT_USE_SELF_CERT=true`, the local and compose default), valid for 13 days with an ECDSA P-256 key, and serves its hash at `/cert`. The frontend pins that hash (`VITE_WEBTRANSPORT_USE_CERT_HASH=true`): Chrome then accepts the certificate without a trusted CA (`serverCertificateHashes`, which takes only certificates valid for at most 14 days).

## Checks

```bash
task backend:test   # go test ./... (the realtime integration tests start Redis and NATS with testcontainers)
```

- The backend exposes `/healthz` (liveness) and `/readyz` (readiness), which the Kubernetes probes use too.
- End to end by hand: two browser sessions in the same room; messages, join/leave events and the history sync.
- Every pull request runs CI ([04-ci-and-releases.md](04-ci-and-releases.md)).
