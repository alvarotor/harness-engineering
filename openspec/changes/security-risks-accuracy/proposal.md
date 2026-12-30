# Proposal

## Why

A check of the accepted-risks table in `docs/standards/security.md` against the repository found four rows that do not
match it: one understates what leaks, one misses an impact, one gives a mitigation that would not work, and one keeps a
dated sign-off the template does not keep (`CONTRIBUTING.md` "Template only: Changing the template").

## What Changes

`docs/standards/security.md`, "Known accepted risks (template defaults)":
- **Traefik Docker API access:** container inspect shows config, labels, and env names **and values** (as in
  `infra/README.md` "Docker API"), not only names.
- **OpenSpec `npm install -g`:** adds the impact that OpenSpec's unpinned dependencies run in the job that reports the
  required `check` status, so a compromised dependency could fake a pass of the harness rules or read the checked-out
  source; the mitigation adds that the required `security` check (gitleaks, govulncheck) runs in a separate job that
  does not install them, and that diff review is the remaining control for the harness rules.
- **`make up` on all interfaces:** the mitigation "bind `127.0.0.1` in the local overlay" would not work, because
  Compose adds an overlay port entry next to the base one (unique key `{ip, target, published, protocol}`). It now says
  to move `"80:80"` from `compose.yaml` into the overlays and publish `127.0.0.1:80:80` in `compose.local.yaml`.
- **Per-role permissions:** drops "Owner accepted the loss on 2026-12-24."; the accepted loss stays in
  `docs/standards/agent-tooling.md`, and each product's owner confirms every row (`new-product.md` step 7).

Not changed: no Compose, CI or harness change; no row added or removed. `infra/README.md` "Residual risk" gets the same
OpenSpec wording.

## Decision change

Template change (`CONTRIBUTING.md` "Template only: Changing the template"): the rule text to edit is the accepted-risks
table in `docs/standards/security.md`. Security review trigger "This standard" applies. The architect validates the
edit. No ADR or registry entry.

## Impact

- Decisions: none.
- Files: `docs/standards/security.md`, `infra/README.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.
