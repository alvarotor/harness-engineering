# Agent tooling (optional, personal)

Tools that help an AI agent or a developer work faster. **None of them are needed to build, test or deploy**
this repository. `make check`, `make doctor` and `scripts/bootstrap.sh` never depend on them.

Why they are not in the bootstrap: the repository stays tool-neutral. The roles are defined only in
[`docs/agents/`](../agents/README.md), and no tool-specific agent configuration is committed. Each tool runs
code on the developer's machine, but it is configured per developer outside the repository, so it is not a
change to the repository and no [security trigger](security.md#security-review-triggers) applies; installing one
needs owner approval ([`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals)), and the owner may ask the
security-reviewer first (accepted risk in [`security.md`](security.md#known-accepted-risks-template-defaults)).

## Where tools are configured
Each developer configures optional tools in their **personal** agent configuration, outside the repository. No personal
tool setting is shared with the team through the repository.

## Rules
- **No tool-specific agent configuration committed; review checks it.** Examples of such paths:
  `.opencode/`, `opencode.json`, `.claude/`, `CLAUDE.md`, `.cursor/`, `.gemini/`, `.agents/`, `.github/agents/`, `.github/prompts/`, `.github/skills/`, `.github/copilot-instructions.md`.
  No harness rule and no ignore-file entry enforce it (rejected by the owner); review catches a committed tool file.
- **Never required.** A role may use a tool when available, but its handoff must not depend on it. Checks
  must pass without it.
- **Tool output is evidence only** if the command and its result are included in the handoff, as with any check.
- **Project tools are different.** Go, Node, buf, golangci-lint and OpenSpec are checked for presence, not pinned to
  host-tool versions. `scripts/bootstrap.sh` reports missing tools and installation guidance but never installs
  them. Android/Termux compatibility is not guaranteed for every tool or Docker Compose. Agents offer
  installation and wait for explicit owner approval before running any installer; diagnostic bootstrap does not
  grant that approval.

## Why and revisit
- **Why:** the roles work with any AI agent tool, or with none: a human follows the same flow with `make` and the
  `openspec` CLI. One mandatory tool would exclude people, and per-tool files are more to keep in sync. Adding or
  dropping a tool needs no repository change.
- **Accepted losses:** tool-enforced per-role file and shell permissions, automatic delegation to subagents, and per-role
  model settings. The tool "ask" guards on dangerous actions are replaced, for `make` targets, by the confirmation in
  [`ARCHITECTURE.md` §6](../../ARCHITECTURE.md#6-delivery-and-environments), which is an accident guard, not an
  equivalent control. The gates stay: `make check`, CI, the `main` ruleset, the reviewer role and the owner gates in
  [`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals). Role boundaries are conventions plus handoff evidence.
- **Revisit when:** the team needs technically enforced per-role permissions (for example after a security incident
  caused by an agent acting outside its role); the team makes one agent tool mandatory; or a committed tool file reaches
  `main` and review does not catch it.

## How tools read AGENTS.md
Claude Code v2.1.277+ reads `AGENTS.md` (root and scoped) only when no `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`
is in the working directory or above (source: https://code.claude.com/docs/en/memory, fetched 2026-12-24). So the repository
commits no `CLAUDE.md` shim. Personal Claude notes go in `~/.claude/CLAUDE.md` or `~/.claude/rules/`, not in a repository
`CLAUDE.local.md`; or set Project instructions to `claude-md-and-agents-md` in `/config`.
