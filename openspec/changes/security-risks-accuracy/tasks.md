# Tasks

## 1. Rule text

- [x] 1.1 Correct the four rows of the accepted-risks table in `docs/standards/security.md` (Docker API inspect, OpenSpec install, `make up` port 80, per-role permissions)
- [x] 1.2 Review round 1 fix: sync the OpenSpec residual-risk line in `infra/README.md` with the `security.md` row
- [x] 1.3 Security review fix: the OpenSpec row names what the separate `security` job covers (gitleaks, govulncheck), that the harness rules and the checked-out source stay exposed, and that diff review is the remaining control

## 2. Review and gate

- [x] 2.0 Owner approves the change (2026-12-30)
- [x] 2.1 Architect validates the rule edit (new session)
  - `HANDOFF architect → orchestrator | change: security-risks-accuracy | done: verdict approve (all four row corrections match the source; only docs/standards/security.md edited; no ADR, registry or changelog; follows CONTRIBUTING "Template only" steps 2, 3, 5); 1 low (infra/README.md:46 goes stale only if a product applies the port-80 mitigation), 2 info, none blocking | evidence: make check → all validations passed; docker compose config on a scratch base "80:80" + overlay "127.0.0.1:80:80" → both entries kept | independent: new session`
- [x] 2.2 Security-reviewer pass (trigger: "This standard"), new session
  - `HANDOFF security-reviewer → orchestrator | change: security-risks-accuracy | done: verdict approve (4 rows match the source, no control weakened); 1 low wording on row 28 (separate security job covers only gitleaks and govulncheck; harness rules and checked-out source stay exposed), applied in 1.3; note: Compose !override is a smaller alternative, current text correct | evidence: make check → all validations passed; make secrets-scan → 36 commits scanned, no leaks found, rc=0; docker compose config merge test → base and overlay port entries both kept | independent: new session`
- [x] 2.3 Reviewer pass (code and docs), new session
  - `HANDOFF reviewer → orchestrator | change: security-risks-accuracy | done: verdict approve (all 4 rows match the source; proposal matches the diff); 2 minor: sync infra/README.md:322 (fixed in 1.2), lane-L documentation step not listed (added as 2.4); 1 unverified nit on Compose !override (not taken: moving the port keeps plain YAML the harness reads); security triggers: "This standard" (security.md:63), routed to 2.2 | evidence: make check → all validations passed; openspec validate security-risks-accuracy --strict → valid; make spec-validate → 1 passed, 0 failed | independent: new session`
- [x] 2.4 Documentation check: done inside the reviewer pass (2.3, new session); only gap found was `infra/README.md:322`, fixed in 1.2
- [x] 2.5 `make check` and `make spec-validate` pass
  - `HANDOFF implementer → orchestrator | change: security-risks-accuracy | done: 1.1–1.3 | docs: docs/standards/security.md, infra/README.md | evidence: make check → "make check: all validations passed" (harness 26 rules, 0 violations); make spec-validate → 1 passed, 0 failed | open: 2.6`
- [x] 2.6 Archive the change and delete the archive folder
- Owner approval of gated items (lane L step 8): the human merge of the pull request
