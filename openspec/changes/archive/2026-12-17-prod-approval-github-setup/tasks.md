# Tasks

Docs and checklist only: no code, no unit tests. Verification is `make check` (harness, spec, template checks) and the
greps stated per task. No user-facing flow, so no e2e. The GitHub settings are set by the owner, not by the repository.

## 1. Decision records (approved by the owner on 2026-12-16; the architect wrote them)

- [x] 1.1 Confirm `docs/decisions/registry.yaml` has open question Q9 and preference P-0001 (`source: user`, rationale, `planned_enforced_by`) and no decision entry was added. Do not edit unless a check fails. Verify: `make harness` passes.
- [x] 1.2 Confirm `docs/decisions/history.yaml` has the two changelog lines dated 2026-12-16 (Q9; P-0001, no decision entry). Do not edit unless a check fails. Verify: `make harness` passes.

## 2. GitHub setup step in `new-product.md`

- [x] 2.1 In `docs/standards/new-product.md`, insert checklist step 6 **GitHub setup (owner, manual)** after step 5 (`make check`): a pointer to the "GitHub setup checklist" (`../../infra/README.md#github-setup-checklist-owner-once-before-any-secret-is-stored`), the whole checklist except items 3, 4, 10 and 11, completed before the first production release, set by hand by the owner. Verify: `grep -n "GitHub setup" docs/standards/new-product.md` shows the step with "before any secret is stored" and "before the first production release".
- [x] 2.2 Renumber the old steps 6–9 to 7–10 in the same file. Verify: `grep -n "checklist step" docs/standards/new-product.md` shows only "checklist step 2".
- [x] 2.3 Verify the status-check names that checklist item 7 names: `grep -n "^  check:\|^  security:" .github/workflows/pr.yml` shows both job ids, and neither job sets a `name:`.

## 3. Generic wording

- [x] 3.1 Replace the hard-coded Q1–Q8 ranges listed in `design.md` (D6). Verify: `grep -rnE "Q[1-9][[:space:]]*[–-][[:space:]]*Q[1-9]" --exclude-dir=.git --exclude-dir=archive .` returns no match outside `openspec/changes/`.
- [x] 3.2 Replace the Q1–Q8 table in `docs/standards/new-product.md` with one sentence that points to `open_questions` in `docs/decisions/registry.yaml`. Verify: `grep -n "^| Q[1-8] " docs/standards/new-product.md` returns nothing.

## 4. Specs

- [x] 4.1 Keep the delta in `specs/delivery/spec.md` (one ADDED requirement, three scenarios). Do not edit `openspec/specs/**` here; `openspec archive` merges it. Verify: `make spec-validate` passes.

## 5. `infra/README.md` GitHub setup checklist (the only edit to that file)

- [x] 5.1 Item 2 (environment `prod`) is **not** edited by this change (trimmed 2026-12-17). Verify: `grep -n "self-review" infra/README.md` returns nothing.
- [x] 5.2 Item 7 (ruleset `main`): add **no bypass actors, admins included**. Verify: `grep -n "bypass" infra/README.md` shows item 7.
- [x] 5.3 "Configured on 2026-12-15" line: add one sentence: the setting added on 2026-12-16 (item 7) counts as set only once the owner confirms it; the owner then updates this line. Date and item list unchanged. Verify: `grep -n "Configured on 2026-12-15" infra/README.md`.
- [x] 5.4 Nothing else in `infra/README.md` changes. Verify: `git diff main -- infra/README.md` shows only the hunks of 5.2–5.3.

## 6. Security review (lane L, triggered by design.md D4)

- [x] 6.1 The security-reviewer reviews this change (scope: `infra/README.md` item 7 and the "Configured on" sentence, `new-product.md` step 6) before the reviewer step. The owner approves the report (AGENTS §7). Verify: the report is in the handoff and the owner's approval is recorded here.
  Done 2026-12-17: verdict approve; Low 1 (step 6 deadline later than the checklist's "before any secret is stored") fixed in step 6 with owner approval; the local `make secrets-scan` could not pull the gitleaks image (Docker Hub unreachable), and the owner accepted that the CI `security` job runs it on the pull request. Report approved by the owner on 2026-12-17.

## 7. Final verification (last group)

- [x] 7.1 Run `make check` and record the real result in the handoff. Verify: output ends with `make check: all validations passed`.
  Done 2026-12-17 (change 1 alone, change 2 edits stashed): `make check: all validations passed`.
- [x] 7.2 Owner only (not verifiable from the repository); handed to the owner in the final report:
  - (a) set `main` no bypass actors, admins included, on this repository, then update the "Configured on" line;
  - (b) the harness not checking the step 6 link anchor: **risk accepted by the owner on 2026-12-17**;
  - (c) plan check: handled by `prod-release-by-developers` (step 6 plan note).
