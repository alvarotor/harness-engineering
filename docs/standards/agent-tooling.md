# Agent tooling (optional, personal)

Tools that help an AI agent or a developer work faster. **None of them are needed to build, test or deploy**
this repository. `make check`, `make doctor` and `scripts/bootstrap.sh` never depend on them.

Why they are not in the bootstrap: the repository stays tool-neutral. The roles are defined only in
[`docs/agents/`](../agents/README.md), and no tool-specific agent configuration is committed (ADR 0002). Each tool runs
code on the developer's machine, so it is a supply-chain change that needs its own review
([security trigger](security.md#security-review-triggers)).

## Where tools are configured
Each developer configures optional tools in their **personal** agent configuration, outside the repository. No personal
tool setting is shared with the team through the repository.

## Rules
- **Never required.** A role may use a tool when available, but its handoff must not depend on it. Checks
  must pass without it.
- **Tool output is evidence only** if the command and its result are included in the handoff, as with any check.
- **Project tools are different.** Go, Node, buf, golangci-lint and OpenSpec are checked for presence, not pinned to
  host-tool versions. `scripts/bootstrap.sh` reports missing tools and installation guidance but never installs
  them. Android/Termux compatibility is not guaranteed for every tool or Docker Compose. Agents offer
  installation and wait for explicit owner approval before running any installer; diagnostic bootstrap does not
  grant that approval.

## How tools read AGENTS.md
Claude Code v2.1.277+ reads `AGENTS.md` (root and scoped) only when no `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`
is in the working directory or above (source: https://code.claude.com/docs/en/memory, fetched 2026-12-24). So the repository
commits no `CLAUDE.md` shim. Personal Claude notes go in `~/.claude/CLAUDE.md` or `~/.claude/rules/`, not in a repository
`CLAUDE.local.md`; or set Project instructions to `claude-md-and-agents-md` in `/config`.
