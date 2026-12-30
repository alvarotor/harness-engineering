# Agent roles

Nine roles. Each role file is the **canonical, tool-neutral contract** and the only definition of a role.
Any AI agent or a person follows it; no tool-specific file repeats or extends it.

| Role | One-line purpose | Writes to |
|---|---|---|
| [orchestrator](orchestrator.md) | Sequences the work, enforces evidence and owner gates. **Entry point** | nothing (delegates only) |
| [architect](architect.md) | Owns decisions, boundaries and decision changes | `docs/adr`, `docs/decisions`, `ARCHITECTURE.md`, `docs/standards`, `docs/agents`, `AGENTS.md` files |
| [planner](planner.md) | Turns requests into approved OpenSpec changes; archives them | `openspec/changes/**`, `openspec/specs/**` (archive), `docs/catalog` (planned entries) |
| [implementer](implementer.md) | Implements tasks with unit and integration tests, and documents them | code, migrations, contracts, service docs, `docs/standards/validation.md` |
| [test-engineer](test-engineer.md) | Independent verification: coverage gaps, contract, migration and e2e tests | tests, `e2e/` |
| [security-reviewer](security-reviewer.md) | ASVS L1 review of security-sensitive changes only | reports only |
| [reviewer](reviewer.md) | Correctness and design fit; last code-quality gate | reports only |
| [documentation](documentation.md) | Verifies each role documented its work; fixes gaps | Markdown docs, `docs/catalog` (fixes only) |
| [devops](devops.md) | Compose, Traefik, CI/CD, deploys (IaC once Q6) | `infra/`, `.github/`, `Makefile`, `scripts/`, root tool configs |

## Separation rules
- **Orchestrator** never edits files, so it cannot do work it should delegate.
- **Security-reviewer** runs only when a [security trigger](../standards/security.md#security-review-triggers) matches.
  The reviewer rejects a triggered change that skipped it.
- **Every role documents its own work** in the same step, using the documentation map below. The documentation role
  verifies this against the diff and fixes descriptive gaps. It is a check, not a substitute.

## Documentation map
What each kind of change must update. The author does it, and documentation verifies it.

| When you change… | Update | Usual author |
|---|---|---|
| a decision, preference or convention | `docs/decisions/registry.yaml` (+ `changelog` in `history.yaml`), ADR + ADR index, affected `docs/standards`, `AGENTS.md` files | architect |
| a deployable's behavior, config or env vars | its `README.md` (purpose, env vars, commands), its `AGENTS.md` if rules change | implementer |
| deployables, data or dependencies | `docs/catalog/services.yaml`; when the deployable becomes `active`, also the dependency diagram in `docs/catalog/README.md` and `ARCHITECTURE.md` §2 | planner (`planned` entry), implementer (`active`, diagram, §2) |
| a contract | the proto comments | implementer |
| personal data fields | the catalog's `personal_data` | implementer |
| infra, Compose, CI, deploys | `infra/**/README.md`, the deploy/rollback notes in the change, `ARCHITECTURE.md` §6 if topology changes | devops |
| tests or the testing approach | the coverage table in `docs/standards/testing.md`; the e2e-not-possible and fuzz-not-applicable reasons in `tasks.md` | test-engineer |
| security controls or risks | status column / accepted risks in `docs/standards/security.md` (through architect if a rule changes) | security-reviewer reports, architect edits |
| validation rules | `docs/standards/validation.md` | implementer |
| developer commands or prerequisites | root `README.md` / `CONTRIBUTING.md`, `make help` text | whoever changes them |

## Flow (run by the orchestrator)

The orchestrator first picks a lane ([`AGENTS.md` §6](../../AGENTS.md#6-lanes)), then runs that lane's steps in
order, one at a time (this is the only copy of the flow):
- **S:** implementer → `make check`. No OpenSpec, no other roles.
- **M:** planner (light change) → **owner approval** → implementer → reviewer, which also does the documentation check → planner archives.
- **L:**
  1. planner (architect when decisions are involved)
  2. **owner approval**
  3. implementer and/or devops
  4. test-engineer
  5. security-reviewer **if triggered**
  6. reviewer
  7. documentation (verifies that each role documented its work)
  8. **owner approval** for gated items
  9. planner archives

Findings at any step go back through the orchestrator to the owning role. After two failed rounds with the same findings, it escalates to the owner.
Any role that finds a change is riskier than its lane (touches a lane-L path or topic) sends it back to the orchestrator to move it up.

## Rules for every role
- Follow [`AGENTS.md`](../../AGENTS.md): session start, precedence, memory protocol, conflict format.
- Document your own work in the same step (documentation map above).
- Run `make check` before every handoff, and include the actual result in the handoff.
- Handoff message:
  `HANDOFF <from> → <to> | change: <name> | done: … | docs: <files updated, or "none needed: reason"> | evidence: <commands + results> | open: …`.
- **Owner approval:** every gated item in [`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals).
- **Independence:** test-engineer, security-reviewer, reviewer and documentation start in a **new session** or are run by
  **another person** than the one who produced the change. Their handoff adds the field
  `independent: new session | other person (<name>)`. A verification handoff without it is returned by the orchestrator.
- **Where handoffs live:** in the change's `tasks.md` (under the task they close) or in the pull request description.
  Chat is not evidence.

## Without an agent tool
Any person, or any AI tool that reads [`AGENTS.md`](../../AGENTS.md), follows the same flow:
1. Read `AGENTS.md` §1, your role file and the lane (`AGENTS.md` §6).
2. Run the flow in order with `make` and the `openspec` CLI ([CONTRIBUTING.md](../../CONTRIBUTING.md)).
3. Record each handoff in the change's `tasks.md` or the pull request, with the `independent` field where it applies.
4. Stop at every owner gate (`AGENTS.md` §7).
