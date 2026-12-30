# Proposal

## Why

"Owner" means five things in the repository, and only one is about people:

- **The owner** approves every gated item (`AGENTS.md` §7), but the text never says who that is. It reads like one
  named person, while the `main` ruleset already lets anyone with write access merge their own pull request and
  several people work in parallel on their own branches.
- **The catalog `owner` field** is required by `catalog-schema`, but it is `unassigned` until teams exist and was only
  meant to feed a `CODEOWNERS` file that the repository does not have.
- **Data, contract and role ownership** (a service owns its database and proto package; a role owns its folder) are
  about code boundaries, not people. They read as the same word.

## What Changes

- `AGENTS.md` §7: define the owner as any developer with write access (in a session, the person driving it); any owner
  may approve any gated item, including their own proposal; agents never approve; every developer is equal (opens a
  branch and changes anything). Say that "owning service" and "owning role" are about code, not people.
- `CONTRIBUTING.md`: a contributor without write access is not an owner ("License and outside contributions"); several
  people work in parallel on their own branches, and how two branches that touch the same decision meet ("Commits and
  branches").
- `infra/README.md`: ruleset item 7 names "any developer with write access" instead of "the owner".
- Remove the catalog `owner` field: `tools/harness` (`catalog-schema`), its tests, `docs/standards/validation.md`,
  `docs/catalog/README.md`, the `services.yaml` header and the catalog row in `docs/agents/README.md`.
- Not changed: approvals are still not recorded by name (add it when an approval is disputed); no `CODEOWNERS`, no
  required approval count.

## Decision change

Template change (`CONTRIBUTING.md` "Template only: Changing the template"), on lane L paths (`infra/`, `tools/harness`):
the rule text to edit is `AGENTS.md` §7, the "License and outside contributions" and "Commits and branches" sections
of `CONTRIBUTING.md`, ruleset item 7 in `infra/README.md` and the `catalog-schema` rule. The architect validates the
edit; the reviewer also does the docs pass. No ADR or registry entry.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Rule text only (`skip_specs: true`).

## Impact

- Affected decisions: none (the registry has no entries).
- Products created from the template: a catalog that still has `owner:` now fails `catalog-schema` (unknown key);
  delete the line.
- Security review: required, the change edits `AGENTS.md` §7 ("Security process" trigger). Who may approve gated items
  is unchanged in practice (the ruleset already allows it); the text now says so. No accepted-risk row for
  self-approval (owner's choice on 2026-12-30).
- Owner approvals: this proposal (approved by the owner in the session of 2026-12-30: "suggestions accepted", "any dev
  can open a branch and make a modification").
