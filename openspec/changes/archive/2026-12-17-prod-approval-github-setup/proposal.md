# Proposal

## Owner approval

Approved by the owner on 2026-12-16:
- (A) the proposal, including the decision records (Q9, P-0001, two `history.yaml` changelog lines);
- (B) `new-product.md`: the Q1–Q8 deferred-choices table is replaced by a pointer to `open_questions` in the registry;
- (C) new-product step 6 "GitHub setup" is a pointer to the "GitHub setup checklist" in `infra/README.md`, not a copy;
- (C2, owner answer option a) step 6 covers items 12 and 13 of that checklist, besides items 1, 2, 5–9; item 11 stays
  template-only; items 3, 4 and 10 stay out (they wait for Q6);
- (1 a, owner answer) the setting the checklist did not state goes **into `infra/README.md` itself**, so that
  checklist is the single record. The owner sets it by hand; this change does not mark it as set.

Trimmed by the owner on 2026-12-17 (prod releases work on trust; change `prod-release-by-developers` records that
decision): the requirement "Prod releases wait for the owner" and the "Prevent self-review off" edit to `infra/README.md`
item 2 are removed, because no prod reviewer exists any more. Owner answers on the open items: (b) the risk that the
harness does not check the step 6 link anchor is **accepted**; (c) the plan check is handled by
`prod-release-by-developers`, which rewrites the step 6 plan note. Trimmed proposal approved by the owner on 2026-12-17.

## Why

The owner wants the solo-by-default GitHub protection recorded and added to the first-product checklist, so each new
product repository gets the same `main` protection. The question lists also name Q1–Q8 by hand in many files; they go
stale when the registry changes.

## What Changes

- **Decision records** (already in the tree; approved under (A); `prod-release-by-developers` supersedes P-0001 and
  resolves Q9 right after this change):
  - `docs/decisions/registry.yaml`: open question **Q9**; preference **P-0001** (`source: user`).
  - `docs/decisions/history.yaml`: two `changelog` lines dated 2026-12-16.
- `infra/README.md` ("GitHub setup checklist"), a limited edit (answer 1 a):
  - item 7 (ruleset `main`) adds **no bypass actors, admins included**;
  - one sentence under the "Configured on 2026-12-15" line: the setting added on 2026-12-16 (item 7) counts as set only
    when the owner confirms it, and the owner then updates that line. The date and the item list are not changed.
  - Nothing else in `infra/README.md` changes (item 2 is not edited).
- `docs/standards/new-product.md`:
  - new checklist step 6 **GitHub setup (owner, manual)**: a **pointer** to the "GitHub setup checklist" in
    `infra/README.md`, not a copy, applied **before any secret is stored (at the latest before the first production
    release)** (security review Low 1, owner-approved 2026-12-17), except items 3, 4, 10 (wait for
    Q6) and 11 (template only); the owner sets the settings by hand.
  - steps 6–9 renumbered to 7–10.
  - the Q1–Q8 deferred-choices table is replaced by one sentence that points to `open_questions` in the registry.
- Generic wording instead of hard-coded "Q1–Q8" ranges (`design.md`, D6): `AGENTS.md`, `ARCHITECTURE.md`,
  `openspec/config.yaml`, `docs/standards/new-product.md`, `docs/agents/architect.md`, `docs/agents/orchestrator.md`.
- `openspec/specs/delivery` (delta, one ADDED requirement): "Main is protected by a ruleset".

## Out of scope

- The prod release rule, the `prod` environment settings (checklist item 2) and Q9's answer: change
  `prod-release-by-developers`.
- Changing `.github/workflows/**`, `infra/**` other than `infra/README.md`, secrets, or `docs/standards/security.md`.
- Force-push or deletion blocks on `main`; the `release tags` ruleset (item 8).
- Making the harness check Markdown link anchors (risk accepted by the owner, item (b)).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `delivery`: ADDED requirement "Main is protected by a ruleset". No existing requirement changes behavior.

## Impact

- Decisions: Q9 and P-0001 as recorded; no ADR, no decision entry. ARCHITECTURE §6 and AGENTS §8 are unchanged here.
- Lane: **L** (registry entries, the GitHub setup checklist, `AGENTS.md` wording).
- Security review: **triggered** (design.md D4: the checklist for GitHub rulesets and Environments). Owner approves the
  report (AGENTS §7).
- e2e: not applicable (no user-facing flow).
