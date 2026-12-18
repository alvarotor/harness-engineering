# 0001. Prod releases by any developer with push access, on trust

- Status: accepted
- Source: user
- Date: 2026-12-17
- Changes the starting rule: ARCHITECTURE §6 "prod: tag `vX.Y.Z` + owner approval" (no earlier ADR)

## Context

The starting rule made every prod release wait for the owner's approval in the GitHub environment `prod` (owner as
required reviewer, P-0001). Q9 asked who may approve prod deploys. The owner wants developers to ship without waiting
for one person, and trusts the people who have push access.

## Decision

- Any developer with push access may merge their own pull request to `main` (deploys dev) and push a tag `vX.Y.Z` on a
  `main` commit (deploys prod). There is **no approval step**: the environment `prod` has no required reviewers.
- Approval, if any, is organisational (between people, e.g. a lead). Nothing in the repository or on the machines
  enforces it.
- Human review of pull requests is optional. The reviewer agent stays the code-quality gate before merge in lanes M
  and L; it is not a deploy gate.
- **Agents never push release tags or trigger prod deploys.** A human pushes the tag, and that act is the approval.
- What stays: the `main` ruleset (pull request, 0 approvals, required checks `check` and `security`, no bypass,
  admins included); the `release.yml` tag-format and on-`main` ancestry checks; environment `prod` limited to tags
  `v*.*.*`; release tags may be created by anyone with write access, but only admins may move or delete them.

## Consequences

- Faster releases; no single person blocks prod.
- Accepted risks, recorded in `docs/standards/security.md`: anyone with write access can deploy prod; a tag on a
  commit not on `main` lets any tag-triggered workflow at that commit use the prod secrets, so unreviewed code can
  reach prod (the ancestry check is a fast fail that the tag pusher can edit, not a gate); a leaked credential that
  can push tags can deploy prod and read `DEPLOY_SSH_KEY` and `DEPLOY_ENV_FILE`. Mitigations: 2FA for everyone with
  write access, no write deploy keys, expiring fine-grained tokens; "agents never push tags" is an agent rule, not
  technically enforced.
- Q9 is resolved; P-0001 is superseded by P-0002.
- Enforced by: `.github/workflows/release.yml` (fast-fail checks), the GitHub setup checklist in `infra/README.md`
  (settings the owner sets by hand), `ARCHITECTURE.md` §6 and `AGENTS.md` §7–§8.
