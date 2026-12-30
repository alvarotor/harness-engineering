# infra/AGENTS.md

Environment and deployment infrastructure. Adds to the root [`AGENTS.md`](../AGENTS.md).
The devops role owns this folder ([`docs/agents/devops.md`](../docs/agents/devops.md)).

Layout:
- `compose/`: `compose.yaml` (base), `compose.local.yaml`, `compose.deploy.yaml`. Each deployable adds its own
  `compose.yaml` fragment in its folder; `make up` merges them all.
- `traefik/`: static config.
- `postgres/`: init scripts (databases + roles per service).
- `env/local/`: dev-only config for `make up`. Dev and prod values come from the release env file and GitHub
  Environments at deploy time; add `env/dev/` or `env/prod/` only when something on the host reads it.
- `deploy/`: deploy script (SSH + Compose).
- Planned: `k8s/` only after an ADR approves Kubernetes; infrastructure as code with Q6.

Rules:
- **Same images everywhere**. Deploy by digest, never by mutable tag. No `container_name`, no `links`,
  no host-path volumes for app state.
- **Edge**:
  - Traefik is the only service with published ports.
  - Routes come from labels with `exposedByDefault=false`.
  - Only the socket proxy mounts `/var/run/docker.sock` (read-only; the proxy allows only the GET/HEAD paths listed in `infra/README.md`).
  - Labels never route port 8081.
- **Networks:**
  - `edge`: Traefik and the deployables.
  - `data`: data stores, backends and migrate jobs.
  - `socket`: Traefik and the socket proxy.
  - Frontends are never on `data`.
- **Config:** `env/local/` holds dev-only values; its only committed secret is the dev Postgres password. Real secrets come from GitHub Environments at deploy time.
  Committing a secret is a stop-the-line incident: rotate it, then purge it from history.
- **Delivery**: merge to `main` deploys dev; tag `vX.Y.Z` on a `main` commit deploys the same digests to prod, with no
  approval step. A human with push access pushes the tag; agents never do ([`ARCHITECTURE.md` §6](../ARCHITECTURE.md#6-delivery-and-environments)).
- **No new infrastructure components** (broker, gateway, cache, cluster, managed DB, IaC) without an accepted decision.
- **Owner approval is required** for: exposure or firewall changes, data volume changes.
