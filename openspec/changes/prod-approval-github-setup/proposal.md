# Proposal

## Owner approval

Approved by the owner on 2026-12-16:
- (A) the proposal, including the decision records (Q9, P-0001, two `history.yaml` changelog lines);
- (B) `new-product.md`: the Q1–Q8 deferred-choices table is replaced by a pointer to `open_questions` in the registry;
- (C) new-product step 6 "GitHub setup" is a pointer to the "GitHub setup checklist" in `infra/README.md`, not a copy;
- (C2, owner answer option a) step 6 covers items 12 and 13 of that checklist, besides items 1, 2, 5–9; item 11 stays
  template-only; items 3, 4 and 10 stay out (they wait for Q6);
- (1 a, owner answer) the two settings the checklist did not state go **into `infra/README.md` itself**, so that
  checklist is the single record. The owner sets them by hand; this change does not mark them as set.

## Why

Prod approval is owner-only today (ARCHITECTURE §6). The owner wants the open question about who may approve prod
recorded (Q9, option (c) as direction: any maintainer once a second person has push access), and the solo-by-default
GitHub protection recorded and added to the first-product checklist, so each new product repository gets the same
setup. The question lists also name Q1–Q8 by hand in many files; they go stale when the registry changes.

## What Changes

- **Decision records** (already in the working tree from the architect; approved under (A)):
  - `docs/decisions/registry.yaml`: open question **Q9** (who may approve prod deploys; needed before a second person
    gets push access); preference **P-0001** (`source: user`): no CODEOWNERS, `main` ruleset with pull request and
    required check, no bypass, owner as prod reviewer.
  - `docs/decisions/history.yaml`: two `changelog` lines dated 2026-12-16.
  - No ADR and no decision entry. The prod rule is unchanged (option (a) stays in force).
- `infra/README.md` ("GitHub setup checklist"), a limited edit (answer 1 a):
  - item 2 (`prod`) adds **"Prevent self-review" off**;
  - item 7 (ruleset `main`) adds **no bypass actors, admins included**;
  - one sentence under the "Configured on 2026-12-15" line: the two settings added on 2026-12-16 count as set only when
    the owner confirms them, and the owner then updates that line. The date and the item list of that line are not changed.
  - Nothing else in `infra/README.md` changes.
- `docs/standards/new-product.md`:
  - new checklist step 6 **GitHub setup (owner, manual)**: a **pointer** to the "GitHub setup checklist" in
    `infra/README.md`, not a copy. It applies the whole checklist **except items 3, 4 and 10** (host and deploy
    settings, waiting for Q6) **and item 11** ("Template repository", template only; product repositories leave it
    off). The step says it is completed **before the first production release**. It names the plan check (rulesets and
    environment required reviewers may need a paid plan for private repositories), and says the owner sets these
    settings by hand, which the repository cannot verify.
  - steps 6–9 renumbered to 7–10 (no other file refers to them).
  - the Q1–Q8 deferred-choices table (lines 49–56) is replaced by one sentence that points to `open_questions` in
    `docs/decisions/registry.yaml` (decision (B)).
  - generic wording for the Q1–Q8 ranges in the sentences around it (see below).
- Generic wording instead of hard-coded "Q1–Q8" ranges (the list is in `design.md`, D6): `AGENTS.md`,
  `ARCHITECTURE.md`, `openspec/config.yaml`, `docs/agents/architect.md`, `docs/agents/orchestrator.md`.
  Q1-specific references stay.
- `openspec/specs/delivery` (delta, two ADDED requirements): the protection that `main` and `prod` need in GitHub
  settings, with scenarios. These are GitHub settings, not repository files, so the owner verifies them by hand.

## Out of scope

- Changing the prod approval rule or answering Q9 (its trigger is a second person with push access).
- Changing `.github/workflows/**`, `infra/**` other than `infra/README.md`, secrets, or `docs/standards/security.md`.
- Editing `infra/README.md` beyond the two items and one sentence listed under "What Changes".
- Setting the GitHub settings on this repository. The owner does that by hand, and then updates the "Configured on" line.
- Force-push or deletion blocks on `main`, and the `release tags` ruleset beyond item 8 of the checklist: not requested.
- Making the harness check that the step 6 link anchor exists. Not accepted: owner-open item (b).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `delivery`: ADDED requirements "Main is protected by a ruleset" and "Prod releases wait for the owner" (delta in
  `specs/delivery/spec.md`). No existing requirement changes behavior.

## Impact

- Affected decisions:
  - **Q9**: new open question (no answer; not reached).
  - **P-0001**: new preference, `source: user`, `planned_enforced_by` names `docs/standards/new-product.md` and
    `.github/workflows/release.yml`. This change edits only the first.
  - **ARCHITECTURE §6 and AGENTS §8** (prod deploys need owner approval, owner-only reviewer): unchanged.
- Decision change: none. Nothing accepted is superseded; no ADR is written in this change (an ADR is needed only if
  option (c) is adopted, under Q9).
- Affected files: those listed under "What Changes"; the change's tasks name each file.
- Lane: **L**. The change records a new preference and a new open question in the registry, edits the GitHub
  setup checklist that governs prod releases, and edits `AGENTS.md` wording; when in doubt, the higher lane applies
  (AGENTS §6).
- Security review: **triggered** (see design.md D4). The change edits the GitHub Environments checklist and relaxes the
  self-review rule of `prod`. Owner approval is required (AGENTS §7).
- e2e: not applicable (no user-facing flow).
- Owner-open items, before archive:
  - (a) set the two new settings on this repository (`prod` self-review off; `main` no bypass), update the
    "Configured on" line, and confirm;
  - (b) the harness does not check the step 6 link anchor: owner confirms the risk is accepted (not accepted yet);
  - (c) check the GitHub plan (rulesets and environment reviewers).
  Archiving needs no owner approval after these are answered.
