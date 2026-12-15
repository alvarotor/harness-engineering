# Proposal

## Why

Traefik is the only exposed container. The pinned `traefik:v3.7.18` has 7 fixable HIGH findings in its Alpine
base (Trivy, `HIGH,CRITICAL`, `--ignore-unfixed`). `v3.8.2` scans clean (OS packages and the Traefik binary), and the
owner chose it over the minimal patch `v3.7.22`.

## What Changes

- Pin `traefik:v3.8.2@sha256:2726607832a1f9475c4b011547ccc27bba3d29bca70841696e46fd3f3cdaf267` (OCI index digest) in
  `infra/compose/compose.yaml` (edge) and `infra/compose/compose.deploy.yaml` (`letsencrypt-init`).
- Update `infra/README.md`: scan results for the edge image and the note on encoded characters and dots.
- Traefik static configuration (`infra/traefik/traefik.yml`) and deploy flags are unchanged.

Behavior notes from the upstream v3.7 → v3.8 migration notes:

- With `sanitizePath` (default on), dot-segments carrying path parameters are now normalized
  (`/foo/..;bar/baz` → `/baz`). Local tests against an echo backend showed the same forwarded paths on `v3.7.18` and
  `v3.8.2` (raw, encoded and `;`-parameter dot-segments are all removed before routing), so no route changes. The
  "Encoded characters and dots" note in `infra/README.md` is corrected: it wrongly said only raw `/../` is removed.
  Encoded dots are still not denied with 400, and backends must still reject `..` (defense in depth).
- The default TLS options now log a post-quantum key-exchange warning (also present from v3.7.22). Accepted as a log
  line; changing TLS options is a separate decision.
- `**.example.com` double wildcards are now allowed in host rules (additive, unused).
- BasicAuth credentials are limited to 1024 bytes (BasicAuth is unused).
- The remaining v3.8 changes concern the Kubernetes providers, which this repository does not use.

Rollback: revert the commit; the previous `v3.7.18` digest is in git history.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The edge keeps the same observable behavior; this is a dependency upgrade (`skip_specs: true`).

## Impact

- Affected decisions: none (the registry has no entries).
- Affected code: the two compose files above and `infra/README.md`.
- Security review: required, the change touches the exposed edge
  ([security triggers](../../../docs/standards/security.md#security-review-triggers)).
- Owner approvals: this proposal; the production rollout follows the normal tag `vX.Y.Z` flow.
