# Tasks

## 1. Rule text

- [x] 1.1 Add the Fuzz and Mutation rows and the fuzz/mutation rule (with `Why:` and `Revisit when:`) to `docs/standards/testing.md`
- [x] 1.2 Add the fuzz item to the "Code" section of `docs/standards/definition-of-done.md`
- [x] 1.3 Add the fuzz `tasks` rule to `openspec/config.yaml`
- [x] 1.4 Add the fuzz responsibility to `docs/agents/implementer.md`, and the fuzz/mutation check and handoff fields to `docs/agents/test-engineer.md`
- [x] 1.5 Review round 1 fixes: seeds-only scope until a fuzz `make` target exists; precise Go seed paths; TS row (Q8); "untrusted" scope in the DoD and `openspec/config.yaml`; `ARCHITECTURE.md` §10 rows and §13 mutation tool row; documentation map in `docs/agents/README.md`; proposal aligned

## 2. Review and gate

- [x] 2.1 Architect validates the rule edit (new session)
  - Round 1: `HANDOFF architect → orchestrator | change: fuzz-mutation-testing | done: verdict changes requested (2 major: fuzzing vs make-only rule, mutation trigger not in §13; 5 minor) | evidence: make check → all validations passed | independent: new session` → fixed in 1.5
  - Round 2: `HANDOFF architect → orchestrator | change: fuzz-mutation-testing | done: all round-1 findings fixed; verdict approve; 2 non-blocking minors in proposal.md (trigger refinement, Why scope), applied | evidence: make check → all validations passed | independent: new session`
- [x] 2.2 Reviewer pass (code and docs), new session
  - Round 1: `HANDOFF reviewer → orchestrator | change: fuzz-mutation-testing | done: verdict changes requested (1 major: fuzzing vs make-only rule; 7 minor); security triggers: none matched | evidence: make check → all validations passed; openspec validate --strict → valid | independent: new session` → fixed in 1.5
  - Round 2: `HANDOFF reviewer → orchestrator | change: fuzz-mutation-testing | done: all 8 round-1 findings resolved; verdict approve; optional minor ARCHITECTURE.md §10 "request" → "request handlers", applied; security triggers: none matched | evidence: make check → all validations passed; openspec validate --strict → valid | independent: new session`
- [x] 2.3 `make check` and `make spec-validate` pass
  - `HANDOFF implementer → orchestrator | change: fuzz-mutation-testing | done: 1.1–1.5 | docs: testing.md, definition-of-done.md, ARCHITECTURE.md §10 §13, docs/agents/README.md, implementer.md, test-engineer.md, openspec/config.yaml | evidence: make check → "make check: all validations passed"; openspec validate fuzz-mutation-testing --strict → valid | open: 2.1, 2.2 round 2; 2.4`
- [x] 2.4 Archive the change and delete the archive folder
