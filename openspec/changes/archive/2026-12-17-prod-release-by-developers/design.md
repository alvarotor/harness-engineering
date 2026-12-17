# Design

## Decisions

### D1. Decision D-0001 and ADR 0001
The owner's statement changes a starting rule (ARCHITECTURE §6 "tag + owner approval"), so it is recorded as decision
D-0001 with ADR `docs/adr/0001-prod-release-by-developers.md` (accepted, `source: user`). There is no earlier ADR, so
the ADR has no `Supersedes:` line; it names the starting rule it changes. `enforced_by`: `.github/workflows/release.yml`
(tag format and ancestry fast fail), `infra/README.md` (the checklist of GitHub settings), `ARCHITECTURE.md`,
`AGENTS.md`.

### D2. P-0001 → P-0002
P-0001 names the owner as prod reviewer, which no longer holds. It moves to `history.yaml` with
`status: superseded`, `superseded_by: P-0002` (R-REG-005 needs a replacement of the same type). P-0002 keeps the parts
that still hold: no CODEOWNERS; `main` ruleset (pull request, 0 approvals, required checks `check` and `security`, no
bypass, admins included); human review optional; the reviewer agent is a code-quality gate before merge in lanes M and
L, not a deploy gate. `enforced_by`: `docs/standards/new-product.md` (step 6) and `infra/README.md` (item 7).

### D3. Q9 resolved
Q9 moves to `resolved_questions` with `resolution`: any developer with push access may release to prod by pushing a
`vX.Y.Z` tag on a `main` commit, with no approval step (new option, not (a) or (c)); D-0001, 2026-12-17.

### D4. AGENTS §7 and §8
§7's list is "owner approval is always required for". "Production deploys" leaves it. The rule the owner gave
("agents never push release tags") is a prohibition, not an approval, so it follows the list as one sentence:
"Agents never push release tags or trigger prod deploys: a human pushes the `vX.Y.Z` tag, and that act is the release
approval (D-0001)." §8 row: "prod only from a tag `vX.Y.Z` on `main`, pushed by a human (never an agent)".

### D5. GitHub settings (checklist in `infra/README.md`)
- Item 2, environment `prod`: **no required reviewers**; deployment branches and tags = **tags `v*.*.*` only**. This
  restriction is the control that keeps branch runs away from prod secrets.
- Item 8, ruleset `release tags` (`refs/tags/v*`): **Restrict updates** and **Restrict deletions** on, bypass =
  **Repository admin** only; **Restrict creations** off, so anyone with write access can create a release tag.
- Item 7 (`main`) unchanged.
- "Configured on" line: the sentence from `prod-approval-github-setup` is extended to items 2 and 8 (changed
  2026-12-17); the owner updates the line after setting them.

### D6. `release.yml`: comments only
Lines 1–3 describe the trust model (no required reviewers, `prod` limited to `v*.*.*` tags, ADR 0001). The
ancestry-check comment says it is a fast fail that whoever pushes the tag can edit, not a gate (accepted risk 2). No
logic change unless the security review requires one.

### D7. `delivery` spec
"Tags release to prod after approval" is renamed and modified (RENAMED + MODIFIED; its scenarios keep their names). "Release checks run before approval and fail closed" is REMOVED and replaced by the ADDED "Release checks run before the deploy and fail closed", because OpenSpec does not let a MODIFIED block rename a scenario ("Image missing after approval"). OpenSpec deltas cannot change the Purpose line, so the
planner updates it right after `openspec archive` ("tag-based prod releases by developers with push access").

### D8. Plan note in `new-product.md` step 6
Rewritten from GitHub's docs: on a private repository, rulesets and the environments' secrets, variables and
deployment branch/tag rules need Pro, Team or Enterprise; public repositories have them free. Required reviewers are
no longer used.

### D9. Security review: TRIGGERED
Triggers (`security.md`): GitHub Environments usage, `.github/workflows/**`, and edits to `security.md` and its accepted
risks. The security-reviewer confirms the three accepted risks and checks that no other control weakens beyond them.
The owner approves the report (AGENTS §7).

## Risks
- The three accepted risks in the proposal (recorded in `security.md`).
- GitHub settings are not verifiable from the repository; the checklist is the single record.
- "Agents never push tags" is a rule, not a technical block (adapter enforcement is out of scope).
