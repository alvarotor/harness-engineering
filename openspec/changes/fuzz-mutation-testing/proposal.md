# Proposal

## Why

Agents write most of the code and most of its tests. Tests that run code without checking its result still reach the
80 % coverage gate, and hand-written cases miss malformed input. Mutation testing finds tests that would not catch a
bug; fuzz testing finds inputs nobody thought of (once the fuzzer runs; this change runs only the seeds, see the
`Revisit when:` in `docs/standards/testing.md`). Today the testing standard mentions neither, so agents never add them.

## What Changes

- `docs/standards/testing.md`: two "when applicable" rows, with the same "do it or record why not" pattern as e2e:
  - **Fuzz:** code that parses or decodes untrusted input, or handles requests, money or security. Go native fuzzing
    (`func FuzzXxx`); its seeds (`f.Add` and `testdata/fuzz/<FuzzName>/`) run in every `go test`, so in `make test`.
    Running the fuzzer itself waits for a `make` target (`Revisit when:`). When it applies and is not added, the
    reason goes in `tasks.md`.
  - **Mutation:** advisory only, on pure domain logic and security code. The tool is a new deferred component in
    `ARCHITECTURE.md` §13 ("the first service with business code"); installing it needs owner approval.
- `ARCHITECTURE.md`: Fuzz and Mutation rows in §10, and the mutation tool row in §13.
- `docs/agents/README.md`: the documentation map names the fuzz-not-applicable reason.
- `docs/standards/definition-of-done.md`: one "Code" item for fuzz tests.
- `openspec/config.yaml`: a `tasks` rule so planners add a fuzz task or the reason it does not apply.
- `docs/agents/implementer.md` and `docs/agents/test-engineer.md`: one responsibility each; the test-engineer reports
  fuzz and mutation status in the handoff.
- Not changed: no blocking mutation gate, no `make fuzz`/`make mutation` target, no harness check for missing fuzz
  tests, no CI fuzzing runs. The reviewer covers it through the Definition of Done.

## Decision change

Template change (`CONTRIBUTING.md` "Template only: Changing the template"): the rule text to edit is the testing table
and rules in `docs/standards/testing.md`, §10 and §13 of `ARCHITECTURE.md`, the "Code" section of
`docs/standards/definition-of-done.md`, the `tasks` rules in `openspec/config.yaml`, the documentation map in
`docs/agents/README.md` and the responsibilities in `docs/agents/implementer.md` and
`docs/agents/test-engineer.md`. The architect validates the edit. No ADR or registry entry.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Rule text only (`skip_specs: true`).

## Impact

- Affected decisions: none (the registry has no entries).
- Products created from the template: new parsers and request handlers come with a fuzz test or a recorded reason.
- Follow-up (separate change, `templates/**` is a security trigger): a fuzz test for `validRequestID` in
  `templates/go-service/internal/platform/requestid.go`.
- Security review: not triggered (`docs/standards/security.md` is not edited; no quality gate is lowered).
- Owner approvals: this proposal (approved by the owner in the session of 2026-12-30: option "b", fuzz rule now,
  mutation rule written with the tool chosen when the first service exists). No tool is installed. Review refined the
  mutation trigger to "the first service with business code" (same as the `depguard` row in `ARCHITECTURE.md` §13),
  because the row covers pure domain logic; the owner accepted it in the same session.
