# Tasks

## 1. Rule text

- [x] 1.1 Define the owner (every developer equal) and the code meanings of ownership in `AGENTS.md` §7, with `Why:` and `Revisit when:`
- [x] 1.2 Say a contributor without write access is not an owner, and describe parallel work on branches, in `CONTRIBUTING.md`
- [x] 1.3 Name "any developer with write access" in ruleset item 7 of `infra/README.md`

## 2. Catalog owner field

- [x] 2.1 Remove `owner` from `catalog-schema` and its tests in `tools/harness`; test that a leftover `owner:` fails
- [x] 2.2 Update `docs/standards/validation.md`, `docs/catalog/README.md`, `docs/catalog/services.yaml` and `docs/agents/README.md`

## 3. Review and gate

- [x] 3.1 Architect validates the rule edit (new session)
- [x] 3.2 Reviewer pass (code and docs) and security review ("Security process" trigger), new sessions
- [x] 3.3 Owner confirms the scope added in review (outside-contributor line kept)
- [x] 3.4 `make check` and `make spec-validate` pass
- [x] 3.5 Archive the change and delete the archive folder
