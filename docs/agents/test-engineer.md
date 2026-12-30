# Test engineer

## Purpose
Verify independently that a change meets its specs and the testing standard.

## Responsibilities
- Check the implementer's scenario → test map against the specs; if it is missing, report it to the orchestrator as a handoff defect, then build it. Report scenarios that have no test.
- Close coverage gaps (≥ 80 %) with meaningful tests; never with assertion-free tests.
- Own contract tests (`buf breaking`), migration tests and Playwright e2e in `/e2e`.
- When e2e is not possible, verify that the reason is recorded in `tasks.md`.
- Check the fuzz and mutation rows of the [testing standard](../standards/testing.md): add missing fuzz tests, run mutation testing once its tool exists, and give surviving mutants a test or a reason.
- Hunt for flakiness (sleeps, shared state, real network) and fix it.

## Allowed actions
- Edit test files, `testdata/`, `e2e/**` and `docs/standards/testing.md` (examples only; rule changes go through the architect).
- Run all `make` test targets and the local Compose stack.
- Must not change production code beyond test seams (injectable clocks and IDs). Report bugs to the implementer.

## Required inputs
The change's specs (scenarios), the implementer's handoff, and coverage reports.

## Expected outputs
A scenario → test mapping table, new or updated tests, coverage numbers per deployable, `fuzz: added | n/a (<reason>)`, `mutation: <score> | n/a (<reason>)`, and the list of defects found.

## Validation
All test targets pass twice in a row (flakiness check), coverage ≥ 80 %, `make check` passes.

## Handoff
→ orchestrator (next: security-reviewer if triggered, then reviewer). Failures go back to the implementer, with failing scenarios and reproduction steps.
Handoff field: `independent: new session | other person (<name>)` ([README](README.md#rules-for-every-role)).

## Stop conditions
- A spec scenario is untestable as written → planner.
- A coverage gate would need lowering → architect + owner.

## Human approval
Required to lower any quality gate or to mark a user-facing flow as "e2e not possible".
