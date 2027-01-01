# WebTransport Chat Demo documentation

One document per topic; the [README](../README.md) has the quick start.

| Document | Contents |
|---|---|
| [01-local-development.md](01-local-development.md) | Running it on your machine: the Docker Compose stack, or the data stores in Compose with `go run` / `npm run dev`; certificates; checks |
| [02-kubernetes.md](02-kubernetes.md) | The local Kubernetes deployment: its layers, domains and hosts file, the certificate's issuer, networking, images, everyday tasks, removing it, upgrading from the old layout |
| [03-configuration.md](03-configuration.md) | The backend's and the frontend's settings, the root `.env` |
| [04-ci-and-releases.md](04-ci-and-releases.md) | CI, `task release`, what `release.yml` publishes, the repository secrets |
| [Realtime framework](../app/backend/internal/frameworks/realtime/README.md) | The backend's realtime layer: hub, sessions, broker, presence, streams, the wire protocol ([繁體中文](../app/backend/internal/frameworks/realtime/README.zh-TW.md)) |

Development process:

| Document | Contents |
|---|---|
| [code-review-guidelines.md](code-review-guidelines.md) | Code review guidelines, shared by people and Claude; CI reads them from the base branch |
| [github-actions-guide.md](github-actions-guide.md) | GitHub Actions and the Claude Code workflows ([繁體中文](github-actions-guide.zh-TW.md)) |
