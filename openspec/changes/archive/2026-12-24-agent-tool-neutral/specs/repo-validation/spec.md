## MODIFIED Requirements

### Requirement: Validated rule set
Validation SHALL check at least: required repository files; registry schema, uniqueness and ADR consistency (existence, status, index); that `enforced_by` paths exist; supersession links; service catalog schema; catalog/filesystem agreement for deployables; required files of active deployables; language rules; role definitions; scoped agent instructions; that relative documentation links resolve; and that every rule is documented.

#### Scenario: Undocumented deployable
- **WHEN** a directory exists under `apps/` or `services/` without a catalog entry
- **THEN** validation fails and asks for a catalog entry or removal of the directory

#### Scenario: Broken documentation link
- **WHEN** a Markdown file links to a relative path that does not exist
- **THEN** validation fails and names the file and the link

#### Scenario: Rule not documented
- **WHEN** a validation rule exists without an entry in the validation standard
- **THEN** validation fails
