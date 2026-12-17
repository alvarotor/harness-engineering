## ADDED Requirements

### Requirement: Active deployables are named in the architecture document
Repository validation SHALL fail when an `active` catalog deployable's path is not mentioned in `ARCHITECTURE.md`. Planned and deprecated deployables MUST NOT be checked by this rule, so a change that only plans a deployable passes validation without editing the architecture document.

#### Scenario: Planned deployable not yet in the architecture document
- **WHEN** a catalog entry has status `planned` and `ARCHITECTURE.md` does not mention its path
- **THEN** this rule reports no violation

#### Scenario: Active deployable missing from the architecture document
- **WHEN** a catalog entry has status `active` and `ARCHITECTURE.md` does not mention its path
- **THEN** validation fails, names the path, and asks to add it to the service boundaries table
