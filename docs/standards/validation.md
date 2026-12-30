# Validation rules

Run all of them with `make check`. Each violation prints `RULE  path: problem` followed by `fix: …`.
Rule IDs are descriptive kebab-case names prefixed by their area (`compose-*`, `ci-*`…), so a violation or a doc
reference says what it checks without this table. Keep them stable once written. `tools/harness` fails
(doc-rules-table) if a rule exists in code but not here, or the reverse.
Why: a bare number (`R-COMPOSE-004`) told the reader nothing about what failed.

| ID | Checks | Typical fix |
|---|---|---|
| required-files | Required repository files exist (root docs, registry, catalog, standards, agent index, OpenSpec config, `scripts/bootstrap.sh`); the bootstrap script is executable | Restore the file / `chmod +x scripts/bootstrap.sh`. Never delete harness files without a decision change |
| registry-schema | Registry parses; IDs are well-formed (`D-NNNN`, `P-NNNN`, `A<n>`, `Q<n>`) and unique; `status`/`source` values are valid | Fix the YAML entry |
| registry-adr-status | Each decision's ADR file exists and its `- Status:` line equals the registry status | Align ADR and registry status |
| registry-adr-indexed | Every ADR file is referenced by a registry decision and listed in `docs/adr/README.md` with the same status | Add the registry entry or the index row |
| registry-enforced-by-exists | Every decision and preference `enforced_by` path exists | Create the enforcing file or move the path to `planned_enforced_by` |
| registry-supersession | `superseded` decisions/preferences name an existing replacement of the same type; other entries don't have `superseded_by` | Follow the decision-change process in CONTRIBUTING.md |
| registry-history | `docs/decisions/history.yaml` (optional) holds only superseded/deprecated decisions and preferences, resolved questions and the changelog; it is merged with the registry for the other registry-* rules | Move current entries back to `registry.yaml` |
| catalog-schema | Catalog schema: unique kebab-case names, `kind` app/service with a matching path, valid `status`, `language`, `domain` (services), `personal_data` present | Fix the catalog entry |
| catalog-language | Language rule: apps use `typescript`, services use `go`, unless a registry decision with that `scope` sets another `default_language` or lists the deployable in its `exceptions` with the same language | Use the default language, or add a justified exception through an approved change |
| catalog-matches-disk | Every folder in `apps/` and `services/` has a catalog entry; `active` entries exist on disk; `planned` entries don't | Add or update the catalog entry (`planned` → `active` when code lands) |
| catalog-deployable-files | Active deployables have `Dockerfile`, `AGENTS.md`, `README.md`, `compose.yaml` and `go.mod` (Go) or `package.json` (TypeScript) | Add the missing file (templates generate them) |
| catalog-depends-on | `depends_on` names existing catalog entries | Fix the dependency name or add the entry |
| compose-ports-traefik-only | In `infra/compose/*.yaml`, `services/*/compose.yaml`, `apps/*/compose.yaml` and `templates/*/compose.yaml`, only the `traefik` service publishes host `ports`; every Compose file parses as YAML | Remove `ports` and route through Traefik; fix the YAML |
| compose-docker-socket | Only the `socket-proxy` service mounts the container runtime socket (`/var/run/docker.sock` or `/run/docker.sock`), and only read-only | Route the request through socket-proxy; mount with `:ro` |
| compose-no-name-link-ops-route | No service sets `container_name` or `links`, and no label routes port 8081 (`loadbalancer.server.port: 8081`) | Remove the key or label; 8081 serves probes only |
| compose-image-digest | Every literal `image:` in those Compose files is pinned by `@sha256:`; references containing `${…}` are exempt because the variable carries the pin | Pin the image by digest (`docker buildx imagetools inspect <image>`) |
| compose-hardening | Every service in a deployable fragment (`services/*`, `apps/*`, `templates/*`) drops `ALL` capabilities, sets `no-new-privileges:true` and has `read_only: true`. `infra/compose` services are exempt: they are hardened case by case | Add `cap_drop: [ALL]`, `security_opt: ["no-new-privileges:true"]` and `read_only: true` |
| compose-socket-proxy | Only `infra/compose/compose.yaml` defines `socket-proxy`; there it sets only reviewed keys (no `entrypoint`, `environment`, `env_file`…), its `command` equals the reviewed allow-list in `tools/harness` (`socketProxyCommand`), `networks` is exactly `[socket]` and the image is `wollomatic/socket-proxy:1.14.0@…` (the allow-list relies on that version anchoring its regexes). Only that file defines the `socket` network, as `internal: true`. No Compose file uses `extends` or a top-level `include`, sets a network `name` or `external`, or defines `traefik` in a deployable fragment. No other service joins `socket` or uses `network_mode`, `pid` or `ipc` of `service:traefik`, `service:socket-proxy` or `container:…` | Restore the reviewed values; a deliberate allow-list change edits `socketProxyCommand` too and gets a security review |
| dockerfile-hardening | Dockerfiles of active deployables and of `templates/*/`: every `FROM` is pinned by `@sha256:` (except `scratch` and earlier stage names); the **final** stage has a non-root `USER` and an active `HEALTHCHECK` (earlier stages are discarded, so they do not count; `HEALTHCHECK NONE` does not count) | Pin the base by digest; set `USER 65532:65532` and `HEALTHCHECK` in the final stage |
| ci-action-sha | Every `uses:` in `.github/workflows/*.yml` is a full 40-character commit SHA, except local `./` actions and `docker://` references | Pin to the commit SHA and keep the tag in a comment |
| ci-workflow-hardening | Every workflow has a top-level `permissions:` key, and no `run:` script interpolates `${{ }}` (pass values through `env:`) | Add `permissions: {contents: read}` and widen per job only where needed; move the expression into `env:` |
| agent-role-sections | Each role in `docs/agents/` has all required sections | Add the missing section |
| agent-scoped-files | Scoped `AGENTS.md` exist for `apps/`, `services/`, `contracts/`, `infra/` | Restore the file |
| doc-links | Relative Markdown links resolve (archived changes, vendored or generated folders and dependencies are skipped) | Fix the link or restore the target |
| doc-rules-table | Rules in code and in this table match | Document the rule here, or remove the stale row |
| doc-architecture-mentions | Every active catalog deployable path is mentioned in `ARCHITECTURE.md` | Update ARCHITECTURE.md §2 |

## Other checks run by `make check`
- `make harness-test`: harness unit tests (coverage ≥ 80 %) and the `scripts/bootstrap.sh` tests (POSIX `sh` with fake tools: OS detection, missing-tool guidance, no installer calls, Termux Docker Compose reporting).
- `make harness-lint`: golangci-lint on the harness.
- `make template-test`: generates `demo` from `templates/go-service` into a temporary folder and runs its `lint` and `test` targets, so the template stays buildable.
- `go -C tools/harness test` also runs `scripts/new-service.sh` on a copy of the template (name rules, refusal without changes, generated service tests).
- `go -C tools/harness test` also runs `scripts/rename.sh` on a copy of the repository (every slug form replaced, file modes kept, the renamed harness builds, refusal without changes).
- `go -C tools/harness test` also runs `infra/deploy/deploy.sh` against a fake `ssh`: no `ssh` call without a pinned host key, secrets staged as 0600 files, `StrictHostKeyChecking=yes` on every call (skipped when `sh`, `tar` or `ssh-keygen` is missing).
- `go -C tools/harness test` also runs `scripts/confirm.sh` (`ARCHITECTURE.md` §6): typed name at a pseudo-terminal from util-linux
  `script` (skipped when `script` is missing), refusal without a terminal unless `CI=true`; and the real `make deploy`
  with a fake `ssh`: without a terminal or `CI` it refuses before `deploy.sh` runs, also with `-i` and `MAKEFLAGS=i`;
  with `CI=true` it reaches `deploy.sh`.
- `make spec-validate`: `openspec validate --all --strict`.

## Planned (arrive with the code they check)
Go layer-import rule, cross-deployable import rule, test-file presence per module and per-deployable coverage.
Template conformance is checked by `make template-test` and dockerfile-hardening.
