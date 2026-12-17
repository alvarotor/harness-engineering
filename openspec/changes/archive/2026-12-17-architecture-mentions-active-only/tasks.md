# Tasks

No user-facing flow, so no e2e.

## 1. Harness rule R-DOC-003

- [x] 1.1 In `tools/harness/internal/check/docs.go` (`checkArchitectureMentions`), check only catalog entries with
  `status: active`. Verify: `make harness-test` passes with coverage ≥ 80 %.
- [x] 1.2 In `tools/harness/internal/check/check_test.go`, the fixture's `ARCHITECTURE.md` names only the active
  deployable, and the R-DOC-003 case removes the active path. Verify: `make harness-test` passes; the case fails
  without 1.1.
- [x] 1.3 `docs/standards/validation.md`: the R-DOC-003 row reads "Every active catalog deployable path is mentioned
  in `ARCHITECTURE.md`". Verify: `make harness` passes (R-DOC-002).

## 2. Documentation map

- [x] 2.1 `docs/agents/README.md`, documentation map row "deployables, ownership, data or dependencies": the planner
  adds the `planned` catalog entry; the implementer sets it `active` and updates `ARCHITECTURE.md` §2 and the
  dependency diagram in `docs/catalog/README.md`. Verify: `grep -n "deployables, ownership" docs/agents/README.md`.

## 3. Specs

- [x] 3.1 Keep the delta in `specs/repo-validation/spec.md`; `openspec archive` merges it. Verify:
  `make spec-validate` passes.

## 4. Final verification

- [x] 4.1 Run `make check` and record the real result. Verify: output ends with
  `make check: all validations passed`.
