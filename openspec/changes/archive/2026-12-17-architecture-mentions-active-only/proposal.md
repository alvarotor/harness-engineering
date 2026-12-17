# Proposal

## Owner approval

Direction chosen by the owner on 2026-12-17: option (b), R-DOC-003 checks active deployables only and the implementer
adds the `ARCHITECTURE.md` mention when a deployable becomes active. Proposal approved by the owner on 2026-12-17.

## Why

A new service is planned before it is built: the planner adds its catalog entry as `status: planned`. R-DOC-003 also
checks planned entries, so `make check` fails until `ARCHITECTURE.md` names the path. The planner may not edit
`ARCHITECTURE.md` (architect-owned; the planner's OpenCode adapter denies it), yet the documentation map in
`docs/agents/README.md` asks the planner to update `ARCHITECTURE.md` §2 and the catalog dependency diagram
(`docs/catalog/README.md`, also denied to the planner). The planner step of every new service therefore cannot pass
`make check`. Reproduced on a temporary copy: a planned `services/orders` entry gives
`R-DOC-003 services/orders is in the catalog but not in ARCHITECTURE.md`.

## What Changes

- `tools/harness` R-DOC-003: only `active` catalog entries must be named in `ARCHITECTURE.md` (today: every entry that
  is not `deprecated`). Planned and deprecated entries are not checked.
- `docs/standards/validation.md`: the R-DOC-003 row says "active".
- `docs/agents/README.md` documentation map, row "deployables, ownership, data or dependencies": the planner adds the
  `planned` catalog entry; the implementer, in the change that lands the code, sets it `active` and updates
  `ARCHITECTURE.md` §2 and the dependency diagram.
- `openspec/specs/repo-validation` (delta): one ADDED requirement for this rule.

Out of scope: role permissions and adapters (unchanged), other catalog rules, the `new-service.sh` hint (fixed
separately as lane S).

## Impact

- Decisions: none. The architecture rule itself (active deployables are listed in `ARCHITECTURE.md` §2) is unchanged;
  only the moment it is checked moves from planning to landing the code.
- Lane M: harness rule and agent documentation inside the existing harness; no new service, infrastructure or
  security trigger.
