# Proposal

## Owner request (2026-12-24, binding)

This repository is a template. Product repositories are created from it with GitHub "Use this template" (fresh history).
The owner does not want the template's own decisions, ADRs, history or OpenSpec specs and archive to reach a product
repository: a product's decisions and specs are about that product only. The template's working tree must be clean now,
so it can be forked with no records to remove.

Owner answers (binding):
1. Remove `openspec/specs/*`. Behaviour stays described in `docs/standards`, `ARCHITECTURE.md` and `docs/agents`.
2. Finish `agent-tool-neutral` first. This change runs after that change is applied and archived (dependency, task 0.1).
3. Mechanism: clean in the template tree itself. No `make init-product` and no GitHub Action.

## Owner approval

Approved by the owner on 2026-12-24 (gate 0.5, after the architect review of task 0.3: 2 rounds, all findings applied).
The approval covers this proposal, the deletion of the accepted records listed under "Decision change" (deleted, not
superseded) and the one-time exception to the `AGENTS.md` §5 steps (design D1); the pull request and git history are the
record. Owner answers to Q-1 to Q-5: `design.md` "Owner answers (2026-12-24)". Apply starts only after
`agent-tool-neutral` is archived (task 0.1).

## Why

Rules and records are mixed in the template: accepted ADRs, registry decisions and preferences, a history file, and specs
that a product would inherit. A product repository must begin with its own records only. The rules the template depends
on (release on trust, agent-free repository, deploy confirmation, ruleset) are starting architecture and stay as rules
in `ARCHITECTURE.md`, `docs/standards/` and `docs/agents/`. Only the records go.

## Decision change

This change removes accepted records. It is a decision change, written out here, and a **one-time exception** to the
`AGENTS.md` §5 steps (new ADR with `Supersedes`, old records set to `superseded` and moved to `history.yaml`, changelog
line): `AGENTS.md` §4 option (c), confirmed by the owner at gate 0.5 (design D1).

- **Deleted, not superseded:** ADR 0001, ADR 0002 and ADR 0003 (files), registry decisions D-0001, D-0002, D-0003, registry
  preferences P-0002 and P-0003, `docs/decisions/history.yaml` content (P-0001 superseded, Q9 resolved, changelog; this
  drops the P-0001 → P-0002 supersede chain from the tree), and the OpenSpec specs and archive. No record is set to
  `superseded` and no changelog line is written.
- **Kept, as rules (no ID):** every rule of those records is kept in the rule text in the place named by the fold map in
  `design.md` (D2). Their decision text is not weakened; the wording that cites IDs or ADR files is replaced.
- **What replaces the records:** (a) the template-only rule in `AGENTS.md` §3 and §5 (marked `**Template only:**`; in the
  template it replaces the last sentence of §5) and the section "Template only: Changing the template" in `CONTRIBUTING.md`
  (design D3), (b) the rule texts this change edits, and (c) the pull request and its git history. Architect review: task 0.3.
- **Not changed:** the decisions themselves (prod releases on trust, agent-free repository, deploy confirmation, main
  ruleset). Their accepted risks in `docs/standards/security.md` stay; only their links and revisit wording change.
- **Answered by the owner (2026-12-24):** products inherit these four starting rules, without ADR IDs (design Q-2: yes).

The orchestrator's earlier "conflict" report is resolved by option (c), a scoped one-time exception for this change; later
template changes follow the template-only rule in (a) and need no exception.

## What Changes

- **Deletions** (architect, planner): `docs/adr/0001-prod-release-by-developers.md`,
  `docs/adr/0002-agent-free-repository.md`, `docs/adr/0003-deploy-confirmation.md` (task 3.1);
  `openspec/specs/{agent-roles,delivery,developer-bootstrap,project-memory,repo-validation,service-template}/spec.md`,
  retired through `openspec archive` with `retire_capabilities: true` (`openspec/specs/.gitkeep` stays; design D4);
  `openspec/changes/archive/` (all archived changes, including `agent-tool-neutral` and this change's own archive copy),
  removed in the same pull request (tasks 9.2–9.4).
- **Emptied records** (architect): `docs/decisions/registry.yaml` (no decisions, no preferences; open questions Q1–Q8 and
  `assumptions: []` stay; header rewritten without template IDs); `docs/decisions/history.yaml` (empty lists, file stays);
  `docs/adr/README.md` (format and index kept, index has no rows, template paragraph removed).
- **Rules and wording** (architect, implementer, devops): fold map in `design.md` D2. Removals of ADR and ID references in
  `AGENTS.md`, `ARCHITECTURE.md`, `CONTRIBUTING.md`, `docs/standards/*`, `docs/agents/*`, `infra/README.md`,
  `infra/AGENTS.md`, `.github/workflows/release.yml` (comment only). Gaps found against the specs are closed in the
  standards and the rule files (design D6, gaps G1–G9).
- **Template-only protocol** (architect): `**Template only:**` markers in `AGENTS.md` §3 and §5, `README.md`, `openspec/config.yaml`,
  the registry and history headers, and the marked section "Template only: Changing the template" in `CONTRIBUTING.md`
  (design D3). Product repositories delete every marked line and every marked section in the existing "Remove template-only
  wording" step of `docs/standards/new-product.md` (`grep -rn "Template only:"`).
- **Harness** (implementer): no rule change; four comment-only edits (tasks 4.1–4.4). Verified on the zero-record tree (design D5):
  the only failures are 16 broken links, fixed in group 2. No new rule (a rule would fail every product repository).
- **Out of scope:** `agent-tool-neutral` content (its ADR text, its deltas, its role docs), product decisions, any change to
  ADR-accepted deployment behaviour, GitHub settings, `.gitignore`, `docs/catalog/services.yaml`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. All six capabilities are removed (REMOVED deltas in `specs/`): the template keeps no specs. Each removed requirement
is mapped to its new location in `design.md` (D6, IDs such as AR-01). The deltas are the review record of the removal; they go
with the archive folder (task 9.4).

## Impact

- **Decisions:** D-0001, D-0002, D-0003 (removed records, rules kept); P-0002, P-0003 (removed records, rules kept);
  P-0001 and Q9 (already in history, no effect). Open questions Q1–Q8: kept, not answered.
- **Lane:** **L**. Reasons: decision change (records removed, template protocol); `.github/workflows/release.yml` (comment);
  `docs/standards/security.md` edited; OpenSpec specs and archive deleted.
- **Security review: triggered.** Reasons: `docs/standards/security.md` is edited ("This standard"), and the deploy script
  `scripts/confirm.sh` gets a comment-only change ("Deploy scripts", precautionary). Not triggered by the `release.yml`
  comment edit (no permission, step or trigger changes). Assessment: design D7.
- **e2e:** not applicable. No user-facing flow; the template has no running service in this change.
- **Unchanged:** behaviour of `make`, CI, deploy, harness rules, validation rule IDs, `templates/` code, `services/`, `apps/`,
  `contracts/`, `scripts/`, `tools/harness` code.
- **Dependency:** `agent-tool-neutral` must be applied and archived first. Its ADR 0002 and ADR 0003, D-0002, D-0003, P-0003
  and its spec deltas are the starting state of this change (design, "Starting state").

## Risks

- **Product repositories must delete the `Template only:` lines.** Until they do, their agents read sentences that say the
  repository keeps no records. Mitigation: the marker is greppable and listed in the product checklist (design Q-1).
- **Rationale leaves the tree.** The context and alternatives of ADR 0001–0003 remain in git history only. Each rule keeps
  a one-line "why" where it matters (design D2). Owner accepts (design Q-3).
- **A template change is deleted, not archived.** The merged tree is clean, but a future reader finds the change only in the
  pull request and git history (design Q-4).
- **Specs could be re-added to the template by an archive.** The template-only protocol forbids it; no mechanical check
  exists (a check would fail every product). Review catches it.
