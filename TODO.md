# To do

## 1. Decide on tighter TLS (your decision)
- Traefik v3.8 warns that the default TLS settings allow non-post-quantum key exchange.
- Option A: keep the defaults and accept the warning.
- Option B: set `minVersion` to TLS 1.3 with post-quantum key exchange only. Stricter; some older clients may fail to connect.
- Tell me the choice. I will update the rule text, and make the change if you pick B.

## 2. Automated dependency updates (your approval)
- Options: Renovate or Dependabot. They open PRs when pinned images or dependencies change, including the Traefik digest.
- New external service, so it needs your approval first.

## 3. Infra image vulnerabilities (report-only, does not block)
- Every infra image is on its newest release (2026-12-30), but upstream has not rebuilt them yet; details in
  `infra/README.md` "Current results". So the report-only `infra-images` job still fails on every pull request.
- When upstream publishes rebuilt images, pin the new digests (`docker buildx imagetools inspect <image>`), run
  `make infra-images` and the scans, and update "Current results". Only if no fix comes, add a reviewed Trivy ignore.
