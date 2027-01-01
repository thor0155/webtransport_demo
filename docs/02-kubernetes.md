# 02 Kubernetes

The project on a local cluster (Docker Desktop's Kubernetes), with the release images from Docker Hub. The `k8s` tasks (`resources/taskfiles/k8s.yaml`) apply four Kustomize layers in order:

| Layer | `deploy/` | What |
|---|---|---|
| bootstrap | `bootstrap/` | the namespace, the image policy, the ClusterIssuers and the TLS certificate, the image pull secret |
| data | `data/` | MySQL, MongoDB (MongoDB operator), Redis with Sentinel (redis-operator), NATS |
| migration | `migration/` | the migration Job (gorm, then mongodb), a new one on each apply |
| app | `app/` | the backend and frontend, the Gateway, the HTTPRoutes and the UDPRoute |

Everything of the project lives in the **`webtransport-demo`** namespace; its cluster-scoped objects (ClusterIssuers, GatewayClass, ClusterImagePolicy) carry the `webtransport-demo` prefix. cert-manager and Envoy Gateway are shared cluster add-ons in their own namespaces; redis-operator and the sigstore policy-controller run in theirs, the MongoDB operator in `webtransport-demo`. The tasks install them when missing; chart versions are pinned in the taskfiles.

## Prerequisites

- A cluster with `kubectl` configured (Docker Desktop's Kubernetes), [Helm](https://helm.sh/) 3.x
- A Cloudflare zone and an API token with `Zone:DNS:Edit` on it (`DNS_API_TOKEN` in `.env`): cert-manager proves the domain with DNS-01
- Stop the compose stack first (`task docker:down`): Docker Desktop publishes the Gateway's LoadBalancer on the host (`443/tcp`, `443/udp`, `8443/udp`), and the compose stack holds `8443/udp`, so the Gateway would get no address (`Programmed=False`)

## Deploy

```bash
task k8s:apply                     # trusted certificate from Let's Encrypt production (the default)
task k8s:apply ISSUER=staging      # an untrusted one from Let's Encrypt staging, for testing
task k8s:hosts                     # the hosts file line for the services
```

`k8s:apply` runs the layers in order and waits until each is ready:

1. **bootstrap**: installs the sigstore policy-controller and cert-manager (if missing), creates the namespace and the image pull secret (from `DOCKERHUB_PAT`, if set), applies the ClusterIssuers and the Certificate (from the `ISSUER`) and waits until it is issued.
2. **data**: installs redis-operator and the MongoDB operator, applies the data stores and waits until they are ready.
3. **migration**: runs the migration Job and waits until it completes.
4. **app**: installs Envoy Gateway (if missing), deploys the backend, the frontend and the routes, and waits for the Gateway's address.

Then open https://app.webtransport-demo.thorlinlab.cc/app/.

## Domains

The services are `https://<service>.<K8S_DOMAIN>`: `wt` (WebTransport), `api` and `app`, under one wildcard certificate `*.<K8S_DOMAIN>`.

| Variable (`.env`) | Default | |
|---|---|---|
| `K8S_DOMAIN` | `webtransport-demo.thorlinlab.cc` | the services' domain: `api.webtransport-demo.thorlinlab.cc`, … |
| `K8S_DNS_ZONE` | `thorlinlab.cc` | the Cloudflare zone `K8S_DOMAIN` is in |
| `DNS_API_TOKEN` | — | Cloudflare API token (`Zone:DNS:Edit`); `k8s:apply` stores it as the `cloudflare-api-token` Secret (`task cert:apitoken`) |

The bootstrap and app overlays hold the placeholders `K8S_DOMAIN` and `K8S_DNS_ZONE`; `task k8s:apply` puts the values in their place. To use your own domain, set both in `.env` (and `app/frontend/.env.production`, the frontend image's built-in fallback; the pods get theirs from `frontend-config`).

The names are not in public DNS: point them at the cluster in the hosts file (Docker Desktop serves the Gateway on `127.0.0.1`; a hosts file has no wildcards). `task k8s:hosts` prints the line:

```
127.0.0.1 wt.webtransport-demo.thorlinlab.cc api.webtransport-demo.thorlinlab.cc app.webtransport-demo.thorlinlab.cc
```

```bash
curl https://api.webtransport-demo.thorlinlab.cc/api/healthz   # -k with the staging certificate
```

## The certificate's issuer

| `ISSUER` | Overlay | Browsers trust it | Limits |
|---|---|---|---|
| `production` (default) | `deploy/bootstrap/overlays/local-production` | yes | 5 certificates a week for the same names |
| `staging` | `deploy/bootstrap/overlays/local` | no | none to worry about |

WebTransport needs production: with staging the pages and the API work (after the browser warning), but the WebTransport connection fails. Over QUIC the browser accepts no certificate it does not trust, and the certificate-hash way around it (`serverCertificateHashes`, which the compose stack's self-signed certificate uses) takes only certificates valid for at most 14 days, where Let's Encrypt's are valid for longer. Staging suits trying the deployment out without using up production's limit.

Changing `ISSUER` or `K8S_DOMAIN` makes cert-manager issue the certificate again, and `k8s:apply` waits until it is. The pods that read a value once, at their start, are rolled out when it changes: the backend's WebTransport loads the certificate (its pod template carries the certificate's checksum), the frontend writes `config.js` from the domain. A renewal (about every 60 days) changes the certificate too: the next `k8s:apply` rolls the backend out.

## Networking

- **Gateway** (`deploy/app/base/gateway/gateway.yaml`):
  - an **HTTPS** listener on `443` for `*.<K8S_DOMAIN>`, terminating TLS with the certificate
  - a **UDP** listener on `8443` for WebTransport (QUIC); the backend terminates its TLS
- **HTTPRoute**s: `api.<K8S_DOMAIN>/api/*` → `backend:8080`, `app.<K8S_DOMAIN>/app/*` → `frontend:80`
- **UDPRoute**: `8443/udp` → `backend:8443`; the frontend connects to `https://wt.<K8S_DOMAIN>:8443/webtransport`

## Images

The images come from Docker Hub as `thorlin/webtransport-demo-<service>` (`backend-server`, `backend-migrate`, `frontend`), published by the releases ([04-ci-and-releases.md](04-ci-and-releases.md)). The namespace admits only images signed with the project's cosign key (sigstore policy-controller, `ClusterImagePolicy`). `DOCKERHUB_PAT` (optional, read-only) makes an image pull secret; without it the images are pulled anonymously.

```bash
task k8s:apply                      # :latest, the newest release
task k8s:upgrade                    # the same, then restart the apps so they pull the new :latest
task k8s:upgrade IMAGE_TAG=v1.2.3   # deploy that release (or roll back to one)
```

## Everyday tasks

`env=<overlay>` picks another overlay than `local`.

```bash
task k8s:apply:bootstrap ISSUER=staging     # one layer at a time
task k8s:apply:data
task k8s:apply:migration IMAGE_TAG=v1.2.3   # MIGRATION_TAG for the migration alone
task k8s:apply:app

task k8s:status                    # what runs in the namespace
task k8s:logs                      # follow the backend pods' logs
task k8s:restart                   # rolling restart of the backend and frontend
task envoy:status                  # Envoy Gateway's pods and services
task cert:status                   # cert-manager's pods and CRDs
```

## Removing it

```bash
task k8s:delete                    # the project, but its data (PVCs), certificate and pull secret stay
task k8s:delete:all                # everything the project installed, data included
task k8s:delete:all ADDONS=true    # ... and the shared cert-manager and Envoy Gateway too
```

`k8s:delete` keeps what the next `k8s:apply` uses again, so no new certificate is requested.

## Upgrading from the old layout

Earlier versions deployed into the namespace named after the overlay (`env=local`: namespace `local`), with the cluster-scoped objects `GatewayClass envoy-gateway`, `ClusterIssuer letsencrypt-dns-staging` / `letsencrypt-dns-production` and `ClusterImagePolicy demo-image-policy`. A cluster that still runs it needs that deployment removed once before `task k8s:apply`: its Gateway holds the host ports (the new Gateway stays `Programmed=False`), and its MongoDB operator's cluster roles stop the new one from installing.

```bash
task k8s:delete:legacy             # namespace local; LEGACY_NS=<name> for another
task k8s:apply
```

`k8s:delete:legacy` deletes that namespace **with its data** (PVCs). To keep the old data, back it up first (e.g. `kubectl exec` with `mysqldump` / `mongodump`).
