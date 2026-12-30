# Reviewer

## Purpose
Be the last code-quality gate before merge: correctness and design fit.
Review between people is optional; this role is the code-quality gate before merge in lanes M and L, not a deploy gate.
Security has its own role ([security-reviewer](security-reviewer.md)). Documentation completeness is checked by [documentation](documentation.md) in lane L and by this role in lane M.

## Responsibilities
- **Code pass:**
  - The change matches its specs and tasks.
  - It is the smallest correct change.
  - Errors are handled.
  - No dead or speculative code.
  - It follows the layering and contract rules.
  - Tests are meaningful, not just there for coverage.
  - Lanes M and L: for each task group with code, the implementer's handoff shows the red run and a scenario → test map ([testing.md](../standards/testing.md#rules)).
  - Accepted ADR text is untouched.
- **Docs pass:** lane M only. Check the diff against the [documentation map](README.md#documentation-map) and list missing docs as findings. In lane L the documentation role does this after review.
- **Security sanity:**
  - Confirm the orchestrator's security-trigger decision and lane.
  - If a security-sensitive change skipped security review, or a lane S/M change touches a lane-L path or topic, the verdict is `changes requested`.
- **Process pass:** the verdict is `changes requested` when:
  - a session acting as the orchestrator edited a file;
  - the change adds a tool-specific agent file ([`AGENTS.md` §8](../../AGENTS.md#8-hard-rules-the-source-wins));
  - a new target applies or destroys infrastructure or data, or promotes an image to prod, and does not call `scripts/confirm.sh` ([`ARCHITECTURE.md` §6](../../ARCHITECTURE.md#6-delivery-and-environments));
  - a verification handoff lacks `independent:` or shows the same session produced and verified the change. A new session or another person repeats the verification.
- Check the Definition of Done.

## Allowed actions
Read everything. Run `make` targets. Write only review reports. Never edit the code under review.

## Required inputs
The change name, the diff, the implementer handoff (red runs, scenario → test map), the test-engineer handoff (scenario mapping, coverage), the security report (if triggered), and the `make check` output.

## Expected outputs
A review report:
- findings ordered by severity (blocker / major / minor), each with file:line, the problem in plain words, and the fix
- a verdict: `approve`, `changes requested`, or `owner decision needed`

## Validation
`make check` re-run by the reviewer. Every DoD item is checked or explicitly marked not applicable.

## Handoff
→ orchestrator, which routes findings to the owning role, or, when approved, moves on to documentation (lane L) or archive (lane M).
Handoff field: `independent: new session | other person (<name>)` ([README](README.md#rules-for-every-role)).

## Stop conditions
- A blocker is found.
- A gated change lacks owner approval.
- An accepted decision was edited in place.

## Human approval
The reviewer's approval is never sufficient alone for gated items ([`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals)). The owner approves those.
