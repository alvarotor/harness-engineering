# Tasks

## 1. Rule text

- [x] 1.1 Add the test-first rule (with `Why:` and `Revisit when:`) to `docs/standards/testing.md`
- [x] 1.2 Add the test-first item to the "Code" section of `docs/standards/definition-of-done.md`
- [x] 1.3 Say test-first in the task-group rule of `openspec/config.yaml` and the unit-test row of `AGENTS.md` §8
- [x] 1.4 Update `docs/agents/implementer.md` (responsibility, handoff), `docs/agents/test-engineer.md` (check the map) and `docs/agents/reviewer.md` (red evidence, input)
- [x] 1.5 Review round 1 fixes: rule limited to task groups that add or change code; red = failing assertion (stub, not a compile error); unit/integration tests, e2e stays with the test-engineer; red-run format; test-engineer reports a missing map as a handoff defect. The unrelated `docs/standards/security.md` edit is not part of this change

## 2. Review and gate

- [x] 2.1 Architect validates the rule edit (new session)
  - Round 1: `HANDOFF architect → orchestrator | change: test-first | done: verdict changes requested (2 major: unrelated security.md rule-ID edit on branch triggers security review and is not in the proposal; the test-first rule and reviewer gate apply to every task group, including groups with no code, so scope to "task groups that add or change code"; 4 minor: compile-error red vs the Why line, test-engineer "build it if missing", e2e ownership of scenario tests, red-run format) | evidence: make check → "make check: all validations passed"; openspec validate test-first --strict → "Change 'test-first' is valid" | independent: new session` → fixed in 1.5
  - Round 2: `HANDOFF architect → orchestrator | change: test-first | done: round 2 verdict approve (all round-1 findings fixed; security.md out of scope and not in the working tree; 2 nits: config.yaml:32 could say "with code", task 2.3 handoff predates 1.5 and needs a fresh make check) | evidence: make check → exit 0 "make check: all validations passed"; openspec validate test-first --strict → "Change 'test-first' is valid" | independent: new session` → both nits applied
- [x] 2.2 Reviewer pass (code and docs), new session
  - Round 1: `HANDOFF reviewer → orchestrator | change: test-first | done: verdict changes requested (1 blocker: docs/standards/security.md:60 edit outside the approved proposal matches the "This standard" security trigger with no security review; 4 minor: testing.md scope of "task group" and red-run evidence format, test-engineer "build it if missing" hides missing evidence, optional CONTRIBUTING/planner wording); security triggers: "This standard" matched via security.md (test-first edits alone match none) | evidence: make check → exit 0 "make check: all validations passed"; openspec validate test-first --strict → "Change 'test-first' is valid" | independent: new session` → fixed in 1.5 (security.md edit dropped from the branch; optional wording skipped)
  - Round 2: `HANDOFF reviewer → orchestrator | change: test-first | done: round 2 verdict approve (all round-1 findings resolved; security.md no longer modified; 3 non-blocking minors: tasks.md:16 round-1 reviewer handoff paraphrased, tasks.md:18 implementer handoff does not cover 1.5, optional testing.md:23 "e2e stays with the test-engineer" unclear in lane M); security triggers: none matched | evidence: make check → exit 0 "make check: all validations passed"; openspec validate test-first --strict → "Change 'test-first' is valid" | independent: new session` → all three applied
- [x] 2.3 `make check` and `make spec-validate` pass
  - `HANDOFF implementer → orchestrator | change: test-first | done: 1.1–1.5 and the round-2 nits | docs: testing.md, definition-of-done.md, openspec/config.yaml, AGENTS.md §8, implementer.md, test-engineer.md, reviewer.md | evidence: make check → "make check: all validations passed"; openspec validate test-first --strict → "Change 'test-first' is valid" | open: 2.4`
- [x] 2.4 Archive the change and delete the archive folder
