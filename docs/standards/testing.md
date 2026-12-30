# Testing standard

What every change must satisfy:

| Layer | Required | Tooling | Gate |
|---|---|---|---|
| Unit | **all hand-written code**: every Go package has `_test.go`; every TS module has a sibling `*.test.ts(x)` | `go test -race`; the frontend stack's runner (Q8) | coverage **≥ 80 %** per deployable and per `packages/*` library |
| Integration | adapters that touch Postgres, other data stores or HTTP | Testcontainers | must pass on PRs touching the deployable |
| Contract | every proto change | `buf breaking --against main`; generated clients compile | blocks merge |
| Migration | every migration | apply to an empty DB and to a DB at the previous release | blocks merge |
| E2E | every user-facing flow, **when possible** | Playwright in `/e2e` on the Compose stack; emails read from Mailpit | blocks merge for covered flows; when not possible, the reason goes in the change's `tasks.md` |
| Fuzz | code that parses or decodes untrusted input, request handlers, money and security logic, **when applicable** | Go native fuzzing (`func FuzzXxx`); its seeds (`f.Add` and `testdata/fuzz/<FuzzName>/`) run in every `go test`, so in `make test`; TS: chosen with the frontend stack (Q8) | seeds must pass; when it applies and is not added, the reason goes in the change's `tasks.md` |
| Mutation | pure domain logic and security code, **when applicable** | a deferred component ([`ARCHITECTURE.md` §13](../../ARCHITECTURE.md#13-deferred-components-and-trigger-conditions)); installing it needs owner approval | advisory: surviving mutants are reported, not blocking |

## Rules
- **Exempt from the unit-test-presence rule:** generated code, type-only files, pure wiring entrypoints (`main.go`, `main.ts(x)`).
  Exempt files are also excluded from coverage. Nothing else is excluded.
- **Coverage thresholds** may be raised per deployable but never lowered without owner approval ([`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals)).
- **Deterministic tests:** no real external network, no sleeps for synchronization, inject clocks and ID generators, no order dependence.
- **Test names describe behavior:** `TestPlaceOrder_RejectsEmptyCart`, `it("rejects an empty cart")`.
- **Fixtures** live next to the tests (`testdata/` in Go). No shared mutable fixtures.
- **Bug fixes** start with a failing test that reproduces the bug.
- **Fuzz and mutation:** fuzz tests run only their seeds until a `make` target runs the fuzzer (`go test -fuzz`); an input that breaks the code (from a bug report, or a fuzz run once that target exists) is committed under `testdata/fuzz/<FuzzName>/`. A surviving mutant gets a test or a reason in the handoff.
  Why: agent-written tests can reach coverage without checking results, and hand-written cases miss malformed input.
  Revisit when: mutation testing should block merges (coverage passes but escaped bugs keep showing weak tests), or a `make` target and CI time for fuzz runs beyond the seeds are wanted.

## Current coverage-gated code
| Module | Command |
|---|---|
| `tools/harness` | `make harness-test` |
