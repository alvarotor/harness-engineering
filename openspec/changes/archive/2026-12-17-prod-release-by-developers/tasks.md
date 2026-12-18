# Tasks

Docs, decision records and workflow comments: no code, no unit tests. Verification is `make check`,
`make spec-validate` and the greps per task. No user-facing flow, so no e2e.

## 1. Decision records (architect)

- [x] 1.1 `docs/decisions/registry.yaml`: add D-0001 (accepted, `source: user`, `adr: docs/adr/0001-prod-release-by-developers.md`, `enforced_by` per design D1; the rationale lives in the ADR, decisions have no `rationale` field); replace P-0001 with P-0002 (design D2); remove Q9 from `open_questions`; drop the P-0001 comment. Verify: `make harness` passes.
- [x] 1.2 `docs/decisions/history.yaml`: P-0001 with `status: superseded`, `superseded_by: P-0002`; Q9 in `resolved_questions` with `resolution`; changelog lines dated 2026-12-17 (D-0001, P-0001 → P-0002, Q9 resolved). Verify: `make harness` passes.
- [x] 1.3 `docs/adr/0001-prod-release-by-developers.md` (short MADR, `- Status: accepted`, `- Source: user`) and its row in `docs/adr/README.md`. Verify: `make harness` passes (R-REG-002, R-REG-003).

## 2. Rules, architecture and standards (architect)

- [x] 2.1 `AGENTS.md` §7 and §8 (design D4). Verify: `grep -n "production deploys" AGENTS.md` returns nothing.
- [x] 2.2 `ARCHITECTURE.md` §6: table trigger, diagram, one bullet with the release rule. Verify: `grep -n "owner approval" ARCHITECTURE.md` returns nothing.
- [x] 2.3 `docs/agents/devops.md`: prepares releases, never pushes release tags; prod deploys leave the approval lists. `docs/agents/orchestrator.md` checked, no change.
- [x] 2.4 `docs/standards/new-product.md` step 6 plan note (design D8).
- [x] 2.5 `docs/standards/security.md`: remove the "Unconfigured prod still shows the approval prompt" row; add the three accepted risks.
- [x] 2.6 `CONTRIBUTING.md` release row.

## 3. Infra and CI (devops)

- [x] 3.1 `infra/README.md`: items 2 and 8, the "Configured on" sentence, the "Release" and "Rollback" sections, the CI table row for `release.yml` (design D5).
- [x] 3.2 `infra/AGENTS.md` lines 30 and 32.
- [x] 3.3 `.github/workflows/release.yml`: comments only (design D6). Verify: `git diff -- .github/workflows/release.yml` changes only `#` lines.

## 4. Specs (planner)

- [x] 4.1 Delta `specs/delivery/spec.md` (one RENAMED + MODIFIED requirement; one REMOVED and replaced by an ADDED requirement). Verify: `make spec-validate` passes.

## 5. Reviews

- [x] 5.1 Security review (design D9): the security-reviewer confirms the three accepted risks and reports findings; the owner approves the report (AGENTS §7).
  Done 2026-12-17: verdict changes requested (wording only), no workflow logic change required; all three accepted
  risks confirmed. MEDIUM 1 ("agents never push release tags" is unenforced, and no prod reviewer backs it up any more):
  owner chose to reword it as "an agent rule, not technically enforced" in `security.md` and ADR 0001 (adapter shell
  rules stay out of scope). LOW 2 (risks 2 and 3 understated): fixed; risk 2 now covers any tag-triggered workflow
  and unreviewed code, risk 3 names `DEPLOY_ENV_FILE`, the credential types and extra mitigations. `make secrets-scan`
  could not run locally (Docker Hub unreachable); gitleaks runs in CI on the pull request (owner accepted). Report and
  accepted risks approved by the owner on 2026-12-17.
- [x] 5.2 Reviewer and documentation checks: no stale prod-approval statement. Verify: `grep -rniE "owner approv|approv" ` on prod/release lines outside `docs/decisions/history.yaml`, `docs/adr/` and `openspec/changes/archive/` finds nothing stale.

## 6. Final verification and archive

- [x] 6.1 `make check` passes; record the real output.
  Done 2026-12-17: `make check: all validations passed`; `make spec-validate`: 7 passed, 0 failed.
- [x] 6.2 `openspec archive prod-release-by-developers`, then update the `delivery` Purpose line (design D7); `make check` and `make spec-validate` pass.
- [x] 6.3 Owner only (not verifiable from the repository); handed to the owner in the final report: set environment `prod` (no required reviewers, tags `v*.*.*` only), the `release tags` ruleset (creation open to writers; updates and deletions limited to admins), keep the `main` ruleset; then update the "Configured on" line in `infra/README.md`.
