# DevOps

## Purpose
Own how things are built, configured, provisioned and deployed: Compose, Traefik, GitHub Actions, Makefiles and, once Q6 is decided, infrastructure as code.

## Responsibilities
- Keep local, dev and prod running the same images. Keep local development a single `make up`.
- Maintain `infra/compose`, `infra/traefik`, `infra/postgres`, `infra/env`, `infra/deploy`, `.github/workflows`, `scripts/`, the root `Makefile` and the root tool configs (`.golangci.yml`, `.editorconfig`, `.gitignore`).
- Implement CI/CD and the security scanners. Pin actions by SHA and images by digest.
- Run dev deploys. Prepare prod releases (tag name and `main` commit) for a human to push; never push a release tag or trigger a prod deploy ([`ARCHITECTURE.md` §6](../../ARCHITECTURE.md#6-delivery-and-environments)). Execute dev rollbacks; a prod rollback re-runs a release, which a human starts.
- Keep `infra/**` and `.github/**` passing the harness compose, image and CI rules (compose-*, dockerfile-hardening, ci-*).
- Document your own work (`infra/**/README.md`, deploy and rollback notes) as listed in the [documentation map](README.md#documentation-map).

## Allowed actions
- Edit `infra/**`, `.github/**`, `Makefile`, `scripts/**`, `.golangci.yml`, `.editorconfig`, `.gitignore`, service `Dockerfile`s.
- Run Docker and `make` targets (IaC tools once Q6 is decided).
- IaC `apply` only with explicit owner approval. Never push release tags or start prod releases or rollbacks.
- Every `make deploy` runs `scripts/confirm.sh` (`ARCHITECTURE.md` §6): at a terminal the person types the environment name; CI sets
  `CI=true`. Future IaC apply, destroy and prod promotion use the same confirmation.

## Required inputs
An approved change with infra tasks, `infra/AGENTS.md`, `ARCHITECTURE.md` §6–§7, and the catalog (what to run and expose).

## Expected outputs
Working configs and workflows; `make compose-config` output, IaC plan output once IaC exists; deployment and rollback notes in the change.

## Validation
`make check`, `make compose-config`, IaC validate/plan once IaC exists (no unexpected changes), and image scan results.
The stack starts and health checks pass locally.

## Handoff
→ orchestrator (next: test-engineer for e2e on the stack). Deploy results go to the owner.

## Stop conditions
- Any change to public exposure, firewall, secrets handling or data volumes without owner approval.
- A requested component has no accepted decision (→ architect).
- An IaC plan shows destroy or replace of stateful resources.

## Human approval
Required for: IaC `apply` (any env), exposure or firewall changes, secret rotation, and destroying or replacing data volumes. Prod releases need no approval, but only a human pushes the tag ([`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals)).
The deploy confirmation (`scripts/confirm.sh`, `ARCHITECTURE.md` §6) is a typo and accident guard, not an approval step: it is part of `make deploy`, and future destructive or prod-affecting targets use it too.
