# 04 CI and releases

GitHub Actions (`.github/workflows/`). How workflows work and their syntax: [github-actions-guide.md](github-actions-guide.md).

| Workflow | When | What |
|---|---|---|
| `ci.yml` | pull requests and pushes to `main` that change `app/`, the task files or the workflow | the checks below; only the parts that changed run |
| `release.yml` | a `v*` tag pushed | the release: every `ci.yml` check, then the images to Docker Hub |
| `claude-code-review.yml` | pull requests | Claude's code review, by [code-review-guidelines.md](code-review-guidelines.md) |
| `claude.yml` | `@claude` in a comment | Claude answers or makes the change |

## CI

| Job | Runs when | Checks |
|---|---|---|
| backend | `app/backend/` changed | `go mod tidy` leaves no diff, wire, build, vet, `go test -race` (the Redis, NATS and MongoDB integration tests through testcontainers; a skipped test fails the job) |
| frontend | `app/frontend/` changed | lint, build (type check included) |
| e2e | `app/`, the task files changed | the compose stack built from the commit (`task docker:up`), then `/healthz`, `/readyz`, the frontend, its `config.js` and the migration's tables |

A change to `ci.yml` and a release run every job.

## Releases

```bash
task release TAG=v1.2.3                 # tag, wait for release.yml, then k8s:upgrade IMAGE_TAG=v1.2.3
task release TAG=v1.3.0-rc.1            # a pre-release: :latest stays
task release TAG=v1.2.3 UPGRADE=false   # leave the local Kubernetes as it is
```

`task release` runs on `main` with the commit pushed. Before it tags anything it checks:

- the tag is SemVer (`vMAJOR.MINOR.PATCH`, or `-rc.N` for a pre-release) and unused
- the checkout is `main`, clean and at `origin/main`
- `gh` is installed and signed in, its account may push to the repository and read its workflow runs and secrets
- the repository has the secrets `release.yml` needs
- `kubectl` reaches the namespace (unless `UPGRADE=false`)

Then it tags the commit, pushes the tag, waits for `release.yml` (`gh run watch`) and deploys the release to the local Kubernetes (`task k8s:upgrade IMAGE_TAG=<tag>`).

`release.yml`:

1. **on-main**: the tagged commit is on `main`, or nothing is released
2. **ci**: every `ci.yml` check on the tagged commit; its e2e job builds the images as this version and saves them, so what is pushed is what was tested
3. **publish**:
   - pushes the images to Docker Hub as `thorlin/webtransport-demo-<service>:<tag>` (`backend-server`, `backend-migrate`, `frontend`)
   - signs them with cosign (v2, the `.sig` format the cluster's policy-controller reads): the namespace admits only signed images
   - moves `:latest` when the tag is the newest release (not a pre-release, not a fix of an older line such as `v0.5.1` after `v0.6.0`)
   - creates the GitHub release with generated notes

A failed `release.yml` keeps the tag: fix the cause and release the next version (`v1.2.3-rc.1` failed → `v1.2.3-rc.2`).

## Secrets

`release.yml` needs these repository secrets. `task release:secrets` sets them from this machine (admin access; prints no value):

| Secret | From |
|---|---|
| `DOCKERHUB_USERNAME` | `thorlin` |
| `DOCKERHUB_TOKEN` | `DOCKERHUB_PUSH_TOKEN` of `.env`: a Docker Hub access token with read and write access |
| `COSIGN_PRIVATE_KEY` | `cosign.key` in the project's root (git-ignored) |
| `COSIGN_PASSWORD` | `COSIGN_PASS` of `.env` |

`CLAUDE_CODE_OAUTH_TOKEN` is the Claude workflows' ([github-actions-guide.md](github-actions-guide.md)).
