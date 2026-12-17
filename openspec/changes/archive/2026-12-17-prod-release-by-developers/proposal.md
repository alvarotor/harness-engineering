# Proposal

## Owner approval

Decision stated by the owner on 2026-12-17 (`source: user`): prod releases work on trust, not on a technical approval.
Proposal approved by the owner on 2026-12-17, with: AGENTS §7 phrasing as a sentence after the gate list; the
corrected plan note (below).

## Why

Today a prod release needs the owner's approval in the GitHub environment `prod` (ARCHITECTURE §6 starting rule,
AGENTS §8, P-0001, Q9). The owner wants developers to release on trust: any developer with push access may merge their
own pull request to `main` (deploys dev) and push a `vX.Y.Z` tag on a `main` commit (deploys prod). Approval, if any,
is organisational, between people; nothing in the repository or the machines enforces it. This answers Q9 with a new
option and changes a starting rule, so it is recorded as decision D-0001 with ADR 0001.

## Decision change

- **Old (starting rule, ARCHITECTURE §6 and AGENTS §8):** prod only from a tag `vX.Y.Z` **with owner approval**; the
  owner is the required reviewer of the environment `prod` (P-0001). Q9 open: who may approve prod deploys.
- **New (D-0001, ADR 0001):** any developer with push access may push a `vX.Y.Z` tag on a `main` commit, which
  deploys prod with **no approval step**. The `prod` environment has no required reviewers. Agents never push release
  tags or trigger prod deploys; a human pushes the tag, and that act is the approval. Human review of pull requests is
  optional; the reviewer agent stays the code-quality gate before merge in lanes M and L, not a deploy gate.
- **What stays:** `main` ruleset (pull request, 0 approvals, required checks `check` and `security`, no bypass, admins
  included); `release.yml` tag-format and on-`main` ancestry checks; environment `prod` limited to tags `v*.*.*`;
  release tags may be created by anyone with write access, but moving or deleting them stays limited to admins.
- **Why:** developers ship without waiting for one person; the owner trusts people with push access, and approval
  between people stays possible outside the tooling.
- **Affected:** everything listed under "What Changes".

## What Changes

- **Decision records** (architect):
  - `registry.yaml`: new decision **D-0001** (accepted, `source: user`, ADR 0001); **P-0001** superseded by new
    preference **P-0002** (no CODEOWNERS; `main` ruleset as above; human review optional; reviewer agent is a
    code-quality gate, not a deploy gate); **Q9** removed from `open_questions`.
  - `history.yaml`: P-0001 (`status: superseded`, `superseded_by: P-0002`); Q9 in `resolved_questions` with its answer;
    changelog lines dated 2026-12-17.
  - `docs/adr/0001-prod-release-by-developers.md` + index row in `docs/adr/README.md`.
- **Rules and architecture** (architect):
  - `AGENTS.md` §7: "production deploys" leaves the owner-gate list; a sentence after the list says agents never push
    release tags or trigger prod deploys (a human pushes the tag; that act is the approval). §8 row: "prod only from a
    tag `vX.Y.Z` on `main`, pushed by a human (never an agent)".
  - `ARCHITECTURE.md` §6: table trigger, diagram (no approval step) and one bullet with the release rule.
  - `docs/agents/devops.md`: prepares releases, never pushes tags; prod deploys leave the approval lists.
    `docs/agents/orchestrator.md`: not affected (it only links to AGENTS §7).
  - `docs/standards/new-product.md` step 6 plan note (see "Plan note" below).
  - `docs/standards/security.md`: remove the risk row "Unconfigured prod still shows the approval prompt"; add three
    accepted risks (below).
- **Infra and CI** (devops):
  - `infra/README.md`: checklist item 2 (`prod`: no required reviewers, tags `v*.*.*` only), item 8 (`release tags`
    ruleset: restrict updates and deletions, bypass = repository admins; creation open to writers), the
    "Configured on" sentence (items 2 and 8 changed on 2026-12-17 count as set only once the owner confirms), the
    "Release" and "Rollback" sections and the CI table row for `release.yml` (no approval step).
  - `infra/AGENTS.md` lines 30 and 32.
  - `.github/workflows/release.yml`: comments only (lines 1–3 and the ancestry-check comment). No logic change.
- `CONTRIBUTING.md` line 55 (release row).
- `openspec/specs/delivery` (delta): "Tags release to prod after approval" and "Release checks run before approval and
  fail closed" lose the approval step; two new requirements (only humans push release tags; `prod` and release tags
  restricted in GitHub). The Purpose line is updated at archive (a delta cannot change it).

### Accepted risks (to `security.md`; the security-reviewer confirms them, the owner approves the report)
1. Anyone with write access can deploy prod by pushing a tag.
2. A tag on a commit that is not on `main` runs that commit's `release.yml` with prod secrets; the ancestry check can be
   edited by whoever pushes the tag, so it is a fast fail, not a gate.
3. A leaked credential that can push tags can deploy prod and read `DEPLOY_SSH_KEY` (root-equivalent on the host).
   Mitigations: 2FA for everyone with write access; agents never push tags.

### Plan note (correction to owner item (c), confirmed by the owner on 2026-12-17)
GitHub docs (2026-12-17): on a **private** repository on GitHub Free, not only rulesets but also environment secrets,
environment variables and deployment branch/tag rules are unavailable (they need Pro, Team or Enterprise); required
reviewers on private repositories needed Enterprise, and they go away. Public repositories get all of them free.
Step 6 will say: "Check the GitHub plan first: on a private repository, rulesets and the environments' secrets,
variables and deployment branch/tag rules need a paid plan (GitHub Pro, Team or Enterprise); a public repository
has them for free."

## Out of scope

- Workflow logic (only comments in `release.yml`), unless the security review requires a change.
- Enforcing "agents never push tags" in agent adapters (`.opencode/agents/*` shell rules): possible later, needs a
  separate owner-approved adapter change; pattern matching on shell commands is easy to bypass.
- Archived changes; `prod-approval-github-setup` (archived before this change).
- Setting the GitHub settings on this repository: the owner does it by hand, then updates the "Configured on" line.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `delivery`: "Tags release to prod after approval" renamed "Tags release to prod" and modified; "Release checks run before approval and
  fail closed" removed and replaced by the new "Release checks run before the deploy and fail closed"; ADDED "Only
  humans push release tags" and "Prod and release tags are restricted in GitHub".

## Impact

- Decisions: D-0001 (new), P-0001 → P-0002, Q9 resolved. Starting rule ARCHITECTURE §6 changed.
- Lane: **L** (decision change, `.github/`, `infra/`, `security.md`).
- Security review: **triggered** (GitHub Environments usage, `.github/workflows/**`, edits to `security.md` and
  accepted risks). Owner approves the report (AGENTS §7).
- e2e: not applicable (no user-facing flow).
