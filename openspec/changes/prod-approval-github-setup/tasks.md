# Tasks

Docs and checklist only: no code, no unit tests. Verification is `make check` (harness, spec, template checks) and the
greps stated per task. No user-facing flow, so no e2e. The GitHub settings are set by the owner, not by the repository.

## 1. Decision records (approved by the owner on 2026-12-16; the architect wrote them in the working tree)

- [ ] 1.1 Confirm `docs/decisions/registry.yaml` has open question Q9 and preference P-0001 (`source: user`, rationale, `planned_enforced_by`) and no decision entry was added. Do not edit unless a check fails. Verify: `make harness` passes.
- [ ] 1.2 Confirm `docs/decisions/history.yaml` has the two changelog lines dated 2026-12-16 (Q9; P-0001, no decision entry). Do not edit unless a check fails. Verify: `make harness` passes.

## 2. GitHub setup step in `new-product.md`

- [x] 2.1 In `docs/standards/new-product.md`, insert checklist step 6 **GitHub setup (owner, manual)** after step 5 (`make check`). The step is a **pointer** to the "GitHub setup checklist" (`../../infra/README.md#github-setup-checklist-owner-once-before-any-secret-is-stored`); it does not copy the settings. Its text:
  - Apply the **whole checklist except items 3, 4, 10 and 11**. Items 3, 4 and 10 are host and deploy settings that wait for Q6. Item 11 (Template repository) is for this template only; product repositories leave it off.
  - Complete it **before the first production release** (a `vX.Y.Z` tag), so `prod` and `main` are protected when it matters.
  - Plan check first: rulesets and environment required reviewers may need a paid plan for private repositories.
  - The owner sets these settings by hand; the repository cannot verify them.
  - Verify: `grep -n "GitHub setup" docs/standards/new-product.md` and `grep -n "infra/README.md" docs/standards/new-product.md` show the step, and the step contains "before the first production release".
- [x] 2.2 Renumber the old steps 6–9 to 7–10 in the same file. Verify: `grep -n "checklist step" docs/standards/new-product.md` shows only "checklist step 2" (unchanged).
- [x] 2.3 Verify the status-check names that the checklist item 7 names: `grep -n "^  check:\|^  security:" .github/workflows/pr.yml` shows both job ids, and neither job sets a `name:` (so the check names equal the ids). Verify: `infra/README.md` item 7 names exactly `check` and `security`.

## 3. Generic wording

- [x] 3.1 Replace the hard-coded Q1–Q8 ranges in `AGENTS.md` (line 8), `ARCHITECTURE.md` (lines 5 and 168), `openspec/config.yaml` (lines 13 and 22), `docs/standards/new-product.md` (lines 24 and 41), `docs/agents/architect.md` (line 16) and `docs/agents/orchestrator.md` (line 12), with the wording in `design.md` (D6). This task does not touch the table; that is 3.2. Keep every Q1-specific and ID-specific reference listed in D6. Verify: `grep -rnE "Q[1-9][[:space:]]*[–-][[:space:]]*Q[1-9]" --exclude-dir=.git --exclude-dir=archive .` returns no match outside `openspec/changes/`.
- [x] 3.2 Replace the Q1–Q8 table in `docs/standards/new-product.md` (lines 49–56) with one sentence that points to `open_questions` in `docs/decisions/registry.yaml`. No table and no alternative. Verify: `grep -n "open_questions" docs/standards/new-product.md` shows the pointer, and `grep -n "^| Q[1-8] " docs/standards/new-product.md` returns nothing.

## 4. Specs

- [ ] 4.1 Keep the delta in `openspec/changes/prod-approval-github-setup/specs/delivery/spec.md` (two ADDED requirements, five scenarios; timing "before the first production release" in scenario "Ruleset not set yet"). Do not edit `openspec/specs/**` here; `openspec archive` merges it. Verify: `make spec-validate` passes.

## 5. `infra/README.md` GitHub setup checklist (the only edit to that file)

- [ ] 5.1 Item 2 (environment `prod`): add **"Prevent self-review" off**, after the existing reviewer and tag rules. Verify: `grep -n "self-review" infra/README.md` shows the item.
- [ ] 5.2 Item 7 (ruleset `main`): add **no bypass actors, admins included**. Verify: `grep -n "bypass" infra/README.md` shows the item.
- [ ] 5.3 "Configured on 2026-12-15" line: add one sentence, and only that: the two settings added on 2026-12-16 (items 2 and 7) count as set only once the owner confirms them, and the owner then updates this line. Do not change the date or the item list. Verify: `grep -n "Configured on 2026-12-15" infra/README.md` shows the same date and items, plus the sentence.
- [ ] 5.4 Nothing else in `infra/README.md` changes. Verify: `git diff -- infra/README.md` shows only the hunks of 5.1–5.3.

## 6. Security review (lane L, triggered by design.md D4)

- [ ] 6.1 After the implementer finishes groups 2–5, the orchestrator calls the security-reviewer on this change (scope: `infra/README.md` items 2 and 7, `new-product.md` step 6, the prod self-review relaxation). The reviewer runs before the reviewer step. Owner approves the security report (AGENTS §7). Verify: the report is attached to the handoff, and the owner's approval is recorded.

## 7. Final verification (last group)

- [ ] 7.1 Run `make check` and record the real result in the handoff. Verify: output ends with `make check: all validations passed`.
- [ ] 7.2 Owner only (not verifiable from the repository):
  - (a) set the two settings on this repository (`prod` self-review off; `main` no bypass actors, admins included), then update the "Configured on" line in `infra/README.md`;
  - (b) confirm that the harness not checking the step 6 link anchor is an accepted risk (not accepted yet);
  - (c) check the GitHub plan (rulesets and environment reviewers).
