# To do

Repo `main` is at `9ed4d46`, with no open PRs.

## 2. Decide on tighter TLS (your decision)
- Traefik v3.8 warns that the default TLS settings allow non-post-quantum key exchange.
- Option A: keep the defaults and accept the warning.
- Option B: set `minVersion` to TLS 1.3 with post-quantum key exchange only. Stricter; some older clients may fail to connect.
- Tell me the choice. I will record it as a decision or open question, and make the change if you pick B.

## 3. Automated dependency updates (your approval)
- Options: Renovate or Dependabot. They open PRs when pinned images or dependencies change, including the Traefik digest.
- New external service, so it needs your approval first.

## 4. Image vulnerabilities (report-only, does not block)
- Mailpit `v1.33.1`: 7 high from its Alpine base. Look for a newer image digest.
- Postgres `17.11-alpine`: 33 high in the OS, plus 26 in the bundled `gosu` binary. Look for a newer image digest.
- Pin new digests with `docker buildx imagetools inspect <image>`, then run `make infra-images`.

## 5. Stale doc section
- `infra/README.md` "Current results (2026-11-11)" is outdated. Update it together with item 4.

## 6. `infra-images` job fails on every pull request
- Trivy finds fixable HIGH CVEs in the Go standard library of the Traefik image (for example CVE-2026-97044, CVE-2026-97053), fixed in Go 1.26.12 and 1.27.5. The image is built with Go 1.27.3.
- The job also failed on the Traefik upgrade PR (#2) and on PRs #4, #5 and #6. It is not a required check, so it does not block merges.
- Fix: move to a Traefik image built with a fixed Go version, or pin a newer digest. Only if neither is possible, add a reviewed Trivy ignore.

## 7. Test the service template after the version updates
- The template's builder `golang:1.26-alpine` (Go 1.26.11) has 4 fixable HIGH stdlib CVEs (fixed in Go 1.26.12), so the first service's PR `deployable` job would fail its image scan; `govulncheck` also finds reachable stdlib issues below 1.26.12.
- After updating all versions (builder digest, `go` line in `go.mod`, Go in CI), test with a demo service: `./scripts/new-service.sh demo /tmp/x`, then `make -C /tmp/x/services/demo lint test image`, `make image-scan IMAGE=harness-engineering-demo:local`, and `govulncheck ./...` in the demo. Then run `make check`, `make vuln` and `make compose-config`.
