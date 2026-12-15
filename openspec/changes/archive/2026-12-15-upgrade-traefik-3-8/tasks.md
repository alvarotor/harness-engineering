# Tasks

## 1. Upgrade the edge image

- [x] 1.1 Pin `traefik:v3.8.2@sha256:2726607832a1f9475c4b011547ccc27bba3d29bca70841696e46fd3f3cdaf267` in `infra/compose/compose.yaml`
- [x] 1.2 Pin the same image in `infra/compose/compose.deploy.yaml` (`letsencrypt-init`)
- [x] 1.3 Confirm no other file references `traefik:v3.7`

## 2. Verify locally

- [x] 2.1 `make compose-config` renders without errors
- [x] 2.2 `make up`: Traefik is healthy, the Mailpit route answers through the edge, and the logs show no new errors
- [x] 2.3 Path handling: a request with an encoded dot or a dot-segment with a path parameter is denied or normalized, never routed past the prefix
- [x] 2.4 Trivy scan of the new image (`HIGH,CRITICAL`, `--ignore-unfixed`) reports 0 findings

## 3. Documentation

- [x] 3.1 Update the scan results for the edge image in `infra/README.md`
- [x] 3.2 Correct the "Encoded characters and dots" note: encoded dot-segments are removed before routing (v3.7.18 and v3.8.2)

## 4. Review and gate

- [x] 4.1 Security review of the edge change
- [x] 4.2 Reviewer pass (code and docs)
- [x] 4.3 `make check` passes
