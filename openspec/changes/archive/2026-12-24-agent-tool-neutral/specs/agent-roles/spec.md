## REMOVED Requirements

### Requirement: Tool adapters follow the canonical definition
**Reason**: the owner decided the repository is agent-free (ADR 0002, D-0002): no tool-specific agent configuration is
committed, so there are no adapters to reference the canonical role files and no tool-level permissions to enforce.
**Migration**: roles are defined only in `docs/agents/` (see "Roles are tool-neutral and usable without an agent").
Per-role boundaries are conventions checked by review and handoff evidence; the lost tool guards are recorded as accepted
risks in `docs/standards/security.md`. The "New session" scenario of the old orchestration rule was part of this removed
requirement; it is not carried forward, because the orchestrator no longer depends on a tool's default agent.

## MODIFIED Requirements

### Requirement: Orchestrated order of work
The orchestrator SHALL classify every request into one of the lanes defined in `AGENTS.md` §6 (S, M or L), choosing the higher lane when in doubt, and SHALL run that lane's steps in the order of the flow in `docs/agents/README.md`. The orchestrator role is a convention: it MUST NOT edit files, and MUST reject a handoff that lacks evidence of the checks it claims. Any tool or person that follows the flow MAY act as the orchestrator; no tool is required.

#### Scenario: Handoff without evidence
- **WHEN** a role hands off claiming checks passed without including the commands and their output
- **THEN** the orchestrator returns the work to that role and does not advance the flow

#### Scenario: Repeated failure
- **WHEN** the same step fails twice with the same findings
- **THEN** the orchestrator escalates to the owner and stops looping

#### Scenario: Small fix
- **WHEN** the owner asks for a fix that changes no observable behavior and touches no lane-L path or topic
- **THEN** the orchestrator runs lane S: the implementer applies it and runs the validation command, with no OpenSpec change and no other roles

#### Scenario: Feature in an existing service
- **WHEN** the owner asks for a feature inside an existing service that needs no new decision
- **THEN** the orchestrator runs lane M: a light OpenSpec change, owner approval, implementation with tests and docs, review including documentation verification, archive

#### Scenario: Risky change
- **WHEN** a request matches a lane-L path or topic
- **THEN** the orchestrator runs planning, owner approval, implementation, independent testing, security review when triggered, review, documentation verification and owner approval of gated items before archive

#### Scenario: Lane too low
- **WHEN** a role finds that a lane S or M change touches a lane-L path or topic
- **THEN** the work returns to the orchestrator, which moves the change to the higher lane

#### Scenario: Orchestrator edits a file
- **WHEN** a session acting as the orchestrator edits a repository file
- **THEN** the reviewer lists it as a finding and the verdict is "changes requested"

## ADDED Requirements

### Requirement: Roles are tool-neutral
Each role SHALL have exactly one definition, in `docs/agents/`, written for a person and for any AI agent. The repository MUST NOT commit tool-specific agent configuration (agent definitions, commands, skills, instruction shims or permission files of any tool). Review enforces this; no tool or ignore rule does.

#### Scenario: Tool-specific file is committed
- **WHEN** a change adds a tool-specific agent file to the repository
- **THEN** the reviewer returns the change with "changes requested", and the file is not merged to main

#### Scenario: Personal configuration stays personal
- **WHEN** a developer keeps a personal tool configuration
- **THEN** it lives outside the repository, and every lane still runs without it

### Requirement: Lanes run without an agent tool
A person with no agent tool MUST be able to run every lane with `make` targets and the `openspec` command-line interface, following the same role definitions.

#### Scenario: Person without an agent runs a lane
- **WHEN** a person with no agent tool runs a lane M or L change
- **THEN** they follow `docs/agents/README.md` step by step, run the validation through `make check` and the OpenSpec steps through the `openspec` CLI, and need no tool-specific file

#### Scenario: Handoffs are written into the change
- **WHEN** a role completes its step, with or without an agent tool
- **THEN** its handoff is recorded in the change's tasks or in the pull request description, not only in a chat session

### Requirement: Independent verification
The verification roles test-engineer, security-reviewer, reviewer and documentation SHALL start in a new session or be run by a different person than the role that produced the change. Each of their handoffs MUST state which, in the field `independent: new session | other person (<name>)`.

#### Scenario: Verification in a new session
- **WHEN** the test-engineer verifies a change after the implementer
- **THEN** the test-engineer's handoff states `independent: new session` or names another person, and the orchestrator accepts it

#### Scenario: Verification without the independence statement
- **WHEN** a verification handoff lacks the `independent` field
- **THEN** the orchestrator returns it to the role and does not advance the flow

#### Scenario: Same session produced and verified the change
- **WHEN** the reviewer finds that the same session that implemented a change also verified it, and the handoff says so
- **THEN** the verdict is "changes requested" until a new session or another person repeats the verification
