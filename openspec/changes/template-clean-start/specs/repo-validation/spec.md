## REMOVED Requirements

### Requirement: Single validation entry point
**Reason**: the template keeps no specs; the entry point is `make check` (`Makefile`, `AGENTS.md` §9).
**Migration**: design.md RV-01.

### Requirement: Validated rule set
**Reason**: the template keeps no specs; the rule list is `docs/standards/validation.md`.
**Migration**: design.md RV-02.

### Requirement: Validation tooling meets the testing standard
**Reason**: the template keeps no specs; the gate is in `docs/standards/testing.md` and `docs/standards/validation.md`.
**Migration**: design.md RV-03.

### Requirement: Bootstrap script stays executable
**Reason**: the template keeps no specs; the rule is R-STRUCT-001 in `docs/standards/validation.md`.
**Migration**: design.md RV-04.

### Requirement: Compose publishing and socket rules are validated
**Reason**: the template keeps no specs; the rules are R-COMPOSE-001 to R-COMPOSE-004 in `docs/standards/validation.md`.
**Migration**: design.md RV-05.

### Requirement: Deployable Compose services drop capabilities
**Reason**: the template keeps no specs; the rule is R-COMPOSE-005 in `docs/standards/validation.md`.
**Migration**: design.md RV-06.

### Requirement: Dockerfile user and health check are in the shipped stage
**Reason**: the template keeps no specs; the rule is R-IMG-001 in `docs/standards/validation.md`.
**Migration**: design.md RV-07.

### Requirement: Active deployables are named in the architecture document
**Reason**: the template keeps no specs; the rule is R-DOC-003 in `docs/standards/validation.md`.
**Migration**: design.md RV-08.
