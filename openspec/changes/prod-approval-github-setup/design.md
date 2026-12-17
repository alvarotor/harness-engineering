# Design

## Decisions

### D1. Decision records: how they enter this change
The architect wrote Q9, P-0001 and two changelog lines in the working tree. The owner approved them on 2026-12-16
(proposal, decision A). They stay as written. No ADR and no new decision entry: P-0001 is a preference (owner
convention), Q9 is an open question, and the prod rule (ARCHITECTURE §6, AGENTS §8) does not change.

### D2. `new-product.md` deferred-choices table: pointer (decided, owner answer B)
The Q1–Q8 table (`docs/standards/new-product.md` lines 49–56) is replaced by one sentence that points to
`open_questions` in `docs/decisions/registry.yaml`. The registry already holds each ID, question and `needed_by`, so a
copy in the standard would drift (Q9 is not in it).

### D3. Step 6 "GitHub setup" is a pointer to the whole checklist (decided, owner answers C, C2, 1 a)
Step 6 points to the "GitHub setup checklist" in `infra/README.md` and does not copy it. It covers the whole checklist
**except items 3, 4, 10 and 11**:
- items 3, 4, 10: host and deploy settings (variables, secrets, host prerequisites), which wait for Q6;
- item 11 "Template repository": this template only; product repositories leave it off.

The checklist is the single record, so the two settings it did not state are written into it (not into the step):
- item 2 (environment `prod`): **"Prevent self-review" off**. Otherwise the owner, who pushes the tag, cannot approve
  their own release;
- item 7 (ruleset `main`): **no bypass actors, admins included**.

Items 12 and 13, in brief (they are part of the whole checklist):
- item 12 "Require approval for all external contributors": the owner approves the CI run of each pull request from
  someone without write access. No cost for a solo owner, who has write access.
- item 13 "Require actions to be pinned to a full-length commit SHA": enforced by `R-CI-001`, which the harness checks.

Status checks on `main` (`check` and `security`, see D3a) and "0 required approving reviews" are in item 7.
The step also names the plan check: rulesets and environment required reviewers may need a paid plan for private
repositories. Not verified here.

### D3a. Why `check` and `security` (reasoning kept)
- Item 7 requires status checks **`check`** and **`security`**, the two jobs of `.github/workflows/pr.yml`. The owner's
  original brief named `check` only; the checklist requires both, because it is the record of the configured repository.
- Job ids verified: `check` (`pr.yml` line 17), `security` (line 39). Neither job sets a `name:`, so the check names
  equal the ids. Task 2.3 checks this again.
- "0 required approving reviews" (item 7: no approval count, so the owner can merge their own pull request) is kept
  for the same reason: a solo owner cannot approve their own pull request.

### D3b. The "Configured on" line (`infra/README.md` line 175)
This change adds one sentence: the two settings added on 2026-12-16 (items 2 and 7 above) are set only once the owner
confirms them, and the owner then updates the line. The change does not state that they are set. The date and item list
of the line are not changed.

### D4. Security review trigger: TRIGGERED (revised 2026-12-16)
The earlier decision (not triggered, "docs only") no longer holds. The change now:
- edits `infra/README.md`, the checklist for GitHub Environments, secrets and ruleset settings; and
- relaxes the prod approval (self-review off for `prod`).

`docs/standards/security.md`, "Security review triggers", row "Secrets and config": **GitHub Environments usage**.
Decision: the security-reviewer reviews the change after the implementer and before the reviewer step, and the owner
approves its report (AGENTS §7: security-sensitive changes). Tracked in tasks group 6. `security.md` itself is not
edited ("any edit to this file" is a trigger), and `P-0001`'s `planned_enforced_by` (`release.yml`) is not edited.

### D5. Step placement
New step 6 after "Run `make check`" (step 5); old steps 6–9 become 7–10. Checked with grep: nothing refers to those
numbers. The only "checklist step" reference, "checklist step 2" (rename), keeps its number.

### D6. Generic wording
Replace each hard-coded range with generic text. Verified by grep (`Q[1-9]\s*[–-]\s*Q[1-9]`, 9 matches):

| File | Line | Now | Replace with |
|---|---|---|---|
| `AGENTS.md` | 8 | `(Q1–Q8)` | `(in the registry)` |
| `ARCHITECTURE.md` | 5 | `(Q1–Q8 in` + the registry link | `(the open questions in` + the registry link |
| `ARCHITECTURE.md` | 168 | `must answer Q1–Q8` | `must answer the open questions in the registry` |
| `openspec/config.yaml` | 13 | `deferred choices Q1-Q8 are asked` | `deferred choices (open questions in the registry) are asked` |
| `openspec/config.yaml` | 22 | `(Q1-Q8)` | `(in the registry)` |
| `docs/standards/new-product.md` | 24 | `Answer Q2–Q8 only when` | `Answer the other open questions only when` |
| `docs/standards/new-product.md` | 41 | `(Q3–Q8)` | `(the other open questions)` |
| `docs/standards/new-product.md` | 49–56 | table Q1–Q8 | one pointer sentence (D2) |
| `docs/agents/architect.md` | 16 | `(Q1–Q8)` | `(in the registry)` |
| `docs/agents/orchestrator.md` | 12 | `(Q1–Q8 in the registry)` | `(in the registry)` |

Kept (Q1- or ID-specific, not a range): `AGENTS.md`/`ARCHITECTURE.md` line 21 (Q1), `new-product.md` lines 23, 35,
40, `services/AGENTS.md` (Q1, Q4), `CONTRIBUTING.md` line 53 (Q1), `docs/catalog/*` (Q1), `apps/AGENTS.md`,
`contracts/AGENTS.md`, `infra/*` (Q6), `security.md`, `engineering.md`, `testing.md`, `definition-of-done.md`,
`openspec/specs/project-memory` (Q1, Q4 scenarios), `scripts/new-service.sh`, `tools/harness` test fixtures, and the
archived changes. None of these is a "Q1–Q8" range. A final grep is a task (group 3).

### D7. Timing of the GitHub setup
Step 6 says the setup is completed **before the first production release** (a `vX.Y.Z` tag). This matches spec
requirement "Main is protected by a ruleset", scenario "Ruleset not set yet", and requirement "Prod releases wait for
the owner". The step text carries the same wording (task 2.1).

## Risks
- The pointer: the list is one click away in the registry. Accepted (D2).
- GitHub settings are not verifiable from the repository. The checklist in `infra/README.md` is the single record;
  the spec scenarios state it.
- Step 6 links to the checklist by anchor. The harness checks only that files exist, not anchors. **Not accepted**:
  owner-open item (b).
- If `pr.yml` job ids change, `check` and `security` in the checklist must change too. Task 2.3 greps the ids.
