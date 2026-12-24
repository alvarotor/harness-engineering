# Architecture Decision Records

Format: short MADR. One decision per file: `NNNN-kebab-title.md`, numbered from `0001`. The ADR number equals the
decision number in [`../decisions/registry.yaml`](../decisions/registry.yaml).

The template's starting rules live in [`ARCHITECTURE.md`](../../ARCHITECTURE.md), [`docs/standards/`](../standards/)
and the `AGENTS.md` files. The template's own ADRs (from `0001`) are inherited by each product repository, whose ADRs
continue the numbering.

- Edit `proposed` ADRs freely.
- Never edit the decision text of an `accepted` ADR. To change it, write a new ADR with `Supersedes: NNNN`
  and set the old one to `superseded`.
- Every ADR has an entry in the registry; the harness checks they match.

Status values: `proposed` → `accepted` → (`superseded` | `deprecated`). `deprecated` = withdrawn without a replacement.
`Source` is either `user` (stated or approved by the owner) or `default` (an agent proposal that was not contested).

| ADR | Title | Status | Source |
|---|---|---|---|
| [0001](0001-prod-release-by-developers.md) | Prod releases by any developer with push access, on trust | accepted | user |
| [0002](0002-agent-free-repository.md) | Agent-free repository: roles as docs, no tool-specific agent configuration committed | accepted | user |
| [0003](0003-deploy-confirmation.md) | Confirmation before every deploy: typed environment name at a terminal, CI only without one | accepted | user |
