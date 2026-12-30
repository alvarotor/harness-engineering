# Proposal

## Why

The security review triggers in `docs/standards/security.md` decide when the security-reviewer runs. Gaps let a change
weaken an ASVS L1 control with no review and no failing check:

- Weakening the checks themselves (harness security rules, gitleaks allowlist, scanner targets, `scripts/confirm.sh`)
  is not a trigger, so the reviewer's "weakens an accepted control" stop condition never gets a chance to fire.
- A new public endpoint on an existing route, a webhook, a file upload, outbound calls to user-supplied URLs or a new
  external service that receives data trigger nothing unless Traefik config changes.
- Database users and grants (`infra/postgres/**`), which keep one database per service, are not a trigger.
- `.github/workflows/**` is limited to permissions; risky triggers, script injection and secret use are not named.
- Build-time downloads, cryptography and the service template are missing.
- "logging changes" matches almost any diff.

`docs/standards/agent-tooling.md` says personal agent tools need a security review, but they live outside the
repository, so no trigger can fire.

## What Changes

- `docs/standards/security.md`: extend the Identity and access, Exposure, Secrets and config, Supply chain, Data and
  Containers rows; narrow "logging changes" to sensitive content; add **Security checks**, **Security process** and
  **Service template** rows; add `Why:` and `Revisit when:` lines.
- `docs/agents/security-reviewer.md`: add checklist items for the new triggers.
- `docs/standards/agent-tooling.md`: say that personal tools are outside the repository, so no trigger fires; installing
  one still needs owner approval (`AGENTS.md` §7), and the owner may ask the security-reviewer first.
- `docs/standards/security.md`: a new accepted-risk row for personal agent tools (owner-approved on 2026-12-30).
- Not changed: the dependency trigger stays as broad as it is; no tooling detects triggers automatically (new tooling
  needs its own approval).

## Decision change

Template change (`CONTRIBUTING.md` "Template only: Changing the template"): the rule text to edit is the "Security
review triggers" section of `docs/standards/security.md`, the security-reviewer checklist and the review sentence in
`docs/standards/agent-tooling.md`. No ADR or registry entry.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Rule text only (`skip_specs: true`).

## Impact

- Affected decisions: none (the registry has no entries).
- Affected files: the three files above.
- Security review: required, the change edits `docs/standards/security.md`
  ([security triggers](../../../docs/standards/security.md#security-review-triggers)).
- Owner approvals: this proposal (approved by the owner in the session of 2026-12-30: "all of them").
