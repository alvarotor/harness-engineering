# To do next day

Repo `main` is at `9ed4d46`, with no open PRs.

## 1. Revoke the token (do first)
- A GitHub token was pasted in chat earlier today. Confirm it is revoked at https://github.com/settings/tokens.

## 2. Decide on tighter TLS (your decision)
- Traefik v3.8 warns that the default TLS settings allow non-post-quantum key exchange.
- Option A: keep the defaults and accept the warning.
- Option B: set `minVersion` to TLS 1.3 with post-quantum key exchange only. Stricter; some older clients may fail to connect.
- Tell me the choice. I will record it as a decision or open question, and make the change if you pick B.

## 3. Automated dependency updates (your approval)
- Options: Renovate or Dependabot. They open PRs when pinned images or dependencies change, including the Traefik digest.
- New external service, so it needs your approval first.

## 4. Copilot agent adapters (your decision)
- Only OpenCode adapters exist. Decide whether to add Copilot adapters. This is a lane M change.

## 5. Image vulnerabilities (report-only, does not block)
- Mailpit `v1.33.1`: 7 high from its Alpine base. Look for a newer image digest.
- Postgres `17.11-alpine`: 33 high in the OS, plus 26 in the bundled `gosu` binary. Look for a newer image digest.
- Pin new digests with `docker buildx imagetools inspect <image>`, then run `make infra-images`.

## 6. Stale doc section
- `infra/README.md` "Current results (2026-11-11)" is outdated. Update it together with item 5.
