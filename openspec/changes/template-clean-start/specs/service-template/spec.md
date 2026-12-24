## REMOVED Requirements

### Requirement: Generated services meet the runtime contract
**Reason**: the template keeps no specs; the contract is `ARCHITECTURE.md` §9 and `templates/go-service/AGENTS.md`.
**Migration**: design.md ST-01.

### Requirement: Generated HTTP servers have timeouts
**Reason**: the template keeps no specs; the timeouts are a new row in `ARCHITECTURE.md` §9 (G5).
**Migration**: design.md ST-02.

### Requirement: Secrets are read from files
**Reason**: the template keeps no specs; the rule is in `ARCHITECTURE.md` §9 and §7 and `infra/README.md` (Secrets).
**Migration**: design.md ST-03.

### Requirement: Generation is safe
**Reason**: the template keeps no specs; the naming and refusal rules are in `docs/standards/engineering.md` (G6).
**Migration**: design.md ST-04.
