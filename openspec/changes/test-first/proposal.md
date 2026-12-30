# Proposal

## Why

Agents write most of the code and its tests. In lane M the same session writes both, with no independent tester, so
tests written after the code tend to confirm the code instead of the spec. A test that was never seen failing may
check nothing, and the 80 % coverage gate cannot tell. Today only bug fixes start with a failing test. The spec
scenarios (WHEN/THEN) are ready-made tests, so writing them first costs little.

## What Changes

- `docs/standards/testing.md`: a "Test-first (lanes M and L)" rule. Each task group that adds or changes code runs
  red → green → cover: red = a unit or integration test per spec scenario, seen failing on its assertion (e2e tests
  are not part of red); green = the smallest code that passes, then refactor; cover = close real gaps to ≥ 80 %.
  The handoff records the red run (command, failing test names) and a scenario → test map. Lane S is exempt.
- `docs/agents/implementer.md`: the test-first responsibility and the red run + scenario → test map in the handoff.
- `docs/agents/test-engineer.md`: checks the implementer's scenario → test map instead of building it from scratch.
- `docs/agents/reviewer.md`: checks the red evidence and the map (lanes M and L); the implementer handoff is an input.
- `docs/standards/definition-of-done.md`: one "Code" item.
- `openspec/config.yaml`: the task-group rule says the tests are written test-first.
- `AGENTS.md` §8: the unit-test row says "written first in lanes M and L".
- Not changed: no new agent role, no flow change, no harness check (commit order is unreliable with squash merges;
  the reviewer checks the handoff evidence). Spec-level red tests by the test-engineer in lane L are a `Revisit when:`.

## Decision change

Template change (`CONTRIBUTING.md` "Template only: Changing the template"): the rule text to edit is the rules in
`docs/standards/testing.md`, the "Code" section of `docs/standards/definition-of-done.md`, the `tasks` rules in
`openspec/config.yaml`, the unit-test row of `AGENTS.md` §8, and the responsibilities, outputs and inputs in
`docs/agents/implementer.md`, `docs/agents/test-engineer.md` and `docs/agents/reviewer.md`. The architect validates
the edit. No ADR or registry entry.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Rule text only (`skip_specs: true`).

## Impact

- Affected decisions: none (the registry has no entries).
- Products created from the template: lane M and L task groups start with failing tests from the spec scenarios.
- Security review: not triggered (no security file or quality gate lowered; a gate is added).
- Owner approvals: this proposal (approved by the owner in the session of 2026-12-30: the small version, the
  implementer writes the red tests from the OpenSpec scenarios; no separate TDD agent).
