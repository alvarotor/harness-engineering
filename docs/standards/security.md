# Security standard

Baseline: **OWASP ASVS Level 1**. This file maps the applicable areas to how they are met.
**Status** is honest: `planned` means not enforced yet. Rows marked *Q7* depend on the identity choice.

| ASVS area | How we meet it | Enforced by | Status |
|---|---|---|---|
| V2/V3 Authentication & sessions | Decided with identity (Q7). Requirements: no custom crypto; short-lived tokens; session cookies `HttpOnly; Secure; SameSite=Lax`; rate-limited login endpoints | identity component config + tests | planned (Q7) |
| V4 Access control | Deny by default; coarse role from the token checked in each service's application layer; resource ownership checks | service unit tests + e2e | planned |
| V5 Validation & encoding | Proto/schema validation at the edge; parameterized SQL only; output encoding by the frontend framework | lint + code review | planned |
| V6 Cryptography | No custom crypto; TLS terminated at Traefik (ACME) | Traefik config | planned |
| V7 Logging | No secrets, tokens, cookies or personal data in logs; JSON with correlation IDs | code review + log tests | planned |
| V8 Data protection | Personal-data inventory per deployable in the catalog; minimum PII in tokens | `docs/catalog/services.yaml` | active |
| V9 Communications | HTTPS only on public hosts, HSTS; internal traffic on private Docker networks | Traefik config | planned |
| V10 Malicious code / dependencies | Lockfiles; gitleaks, `govulncheck` and Trivy in CI; images and actions pinned by digest/SHA | CI + `tools/harness` (compose-image-digest, dockerfile-hardening, ci-action-sha) | active |
| V12/V13 API | CORS allowlist per env (frontend origins only); no wildcard origins with credentials | service config tests | planned |
| V14 Configuration | Secrets only from GitHub Environments, as files with mode 0600; SSH host keys pinned; non-root, `cap_drop: ALL`, `no-new-privileges`, read-only rootfs | CI + `tools/harness` (compose-*, dockerfile-hardening, ci-*) | active |

## Known accepted risks (template defaults)
Accepted for the template. A product's owner reviews and confirms them when starting the product
([`new-product.md`](new-product.md) checklist); each later change to this table needs owner approval.

| Risk | Mitigation / trigger |
|---|---|
| No database backups | Mandatory before real user data in prod (decided with Q6) |
| Traefik has Docker API access (through a proxy) | Proxy allow-lists only the `GET` paths Traefik needs (ping, version, events, container list/inspect, networks); `archive`, `export`, `logs`, `attach` and all writes are denied; isolated network, non-root; compose-socket-proxy fails on a change to the allow-list, the proxy's networks or image version, or any proxy setting outside the reviewed set, and on another service joining the proxy's network (checks: `docs/standards/validation.md`). Container inspect still shows config and env names, so secrets are passed as files (`<NAME>_FILE`), never in env values or labels |
| Deploy user is in the `docker` group (root-equivalent on the host) | One dedicated host per environment, with a different host and a different `DEPLOY_SSH_KEY` for `dev` and `prod` (not technically enforced: a shared host or key makes the `dev` key, used on every merge to `main`, root on prod); SSH only with the deploy key, its `authorized_keys` line prefixed with `restrict`, and a pinned host key. Revisit with hosting (Q6) |
| CI installs OpenSpec with `npm install -g` without a lockfile | Exact version pinned; CI-only. Revisit when the repo has a Node lockfile |
| Committed dev-only Postgres password in `infra/env/local/` | Local only; deploy never reads `infra/env/local` |
| No HSTS or security headers yet | Add a Traefik headers middleware before the first public route |
| Fixable HIGH/CRITICAL CVEs in third-party infra images (e.g. Postgres OS packages and bundled `gosu`) | Internal networks only, never published; a non-blocking CI job reports them; bump pinned digests when upstream rebuilds |
| Postgres starts as root for its init, then drops to uid 70 | Official image behaviour; data network only |
| Traefik may bind any port (`ip_unprivileged_port_start=0` in its own namespace) | Traefik is the only service with published ports; runs as non-root |
| No image signing or provenance | Images deployed by digest from GHCR; add signing when a second publisher or third-party consumers appear |
| Post-deploy smoke test accepts any status below 500 | No public route exists yet; require an expected status on a health path with the first public route |
| Traefik does not reject encoded dots (`%2e`) in paths (no option exists) | Traefik's `sanitizePath` removes dot-segments before routing, so they cannot pass a path prefix; a backend's own router may not, so backends must normalise and reject `..`; add a middleware with the first public route if needed |
| Anyone with write access can deploy prod by pushing a `vX.Y.Z` tag (no approval step, [`ARCHITECTURE.md` §6](../../ARCHITECTURE.md#6-delivery-and-environments)) | Write access only for trusted developers; agents never push release tags (an agent rule, not technically enforced); only admins may move or delete release tags; organisational approval between people where wanted |
| A tag on a commit not on `main` lets any workflow at that commit that runs on a tag push use the `prod` secrets, so code that skipped the `main` checks and review can reach prod; the ancestry check in `release.yml` can be edited by whoever pushes the tag, so it is a fast fail, not a gate | `prod` accepts only `v*.*.*` tags, so branch and pull request runs get no prod secrets; same trust boundary as the risk above |
| A leaked credential that can push tags (password session, SSH key, personal access token, deploy key or app token with `contents: write`) can deploy prod and read `DEPLOY_SSH_KEY` (root-equivalent on the host) and `DEPLOY_ENV_FILE` | 2FA for everyone with write access (it protects only the web login); no deploy keys with write access; fine-grained personal access tokens with an expiry; review installed apps with `contents: write`; agents never push tags (an agent rule, not technically enforced); on any suspected leak revoke the credential and rotate `DEPLOY_SSH_KEY` and `DEPLOY_ENV_FILE` |
| Per-role file and shell permissions are not enforced by any tool ([`docs/standards/agent-tooling.md`](agent-tooling.md)) | Roles are conventions: handoff evidence and review. The four verification roles run in a new session or by another person, and the handoff says which (`independent` field). Owner accepted the loss on 2026-12-24. Revisit when: the team needs technically enforced per-role permissions (see `agent-tooling.md`) |
| A deploy needs a typed environment name at a terminal, or `CI=true`; the check guards against accidents only: any process that sets `CI=true`, or runs it under a pseudo-terminal and types the name, passes it, including an agent ([`ARCHITECTURE.md` §6](../../ARCHITECTURE.md#6-delivery-and-environments)) | The SSH key and the prod secrets exist only in the GitHub environment; the release path runs after the tag checks; agents never push tags or trigger prod deploys (existing row). Revisit when: a deploy goes to the wrong environment because a script set `CI=true`, or a second person's approval is wanted (see `ARCHITECTURE.md` §6) |
| GDPR applicability undetermined | Personal-data inventory kept current; decide once the launch country is known (Q3) |

## Security review triggers
The orchestrator calls the security-reviewer, and the owner must approve, when a change touches any of these:

| Trigger | Examples |
|---|---|
| Identity and access | the identity component; token verification; role or permission checks; session/cookie/token settings |
| Exposure | Traefik labels or config, published ports, networks, the socket proxy, firewall rules, CORS allowlists |
| Secrets and config | env handling of secrets, `infra/env/**`, GitHub Environments usage, `.github/workflows/**` permissions, deploy scripts |
| Supply chain | new or upgraded dependencies (`go.mod`, `package.json`, lockfiles), base images, GitHub Actions versions |
| Data | new personal-data fields, contracts or events carrying PII, migrations on tables with PII, logging changes |
| Containers | `Dockerfile` users, capabilities, mounts |
| This standard | any edit to this file or to accepted risks |
