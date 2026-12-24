## REMOVED Requirements

### Requirement: Pull requests are checked and scanned
**Reason**: the template keeps no specs; the behaviour is in `infra/README.md` (CI workflows, security scans).
**Migration**: design.md DL-01.

### Requirement: Merges publish once and deploy to dev
**Reason**: the template keeps no specs; the behaviour is in `ARCHITECTURE.md` §6 and `infra/README.md`.
**Migration**: design.md DL-02.

### Requirement: Tags release to prod
**Reason**: the template keeps no specs; the behaviour is in `ARCHITECTURE.md` §6 (G7) and `infra/README.md` (Release, Rollback).
**Migration**: design.md DL-03.

### Requirement: Deploy host keys are pinned
**Reason**: the template keeps no specs; the behaviour is in `infra/README.md` (host key procedure, Deploy step 4).
**Migration**: design.md DL-04.

### Requirement: Deploy secrets are files on the host
**Reason**: the template keeps no specs; the behaviour is in `infra/README.md` (Secrets, Deploy; G9).
**Migration**: design.md DL-05.

### Requirement: Workflow dependencies are pinned and permissions are declared
**Reason**: the template keeps no specs; the rule is in `infra/README.md` (CI) and `ARCHITECTURE.md` §6; checked by R-CI-001 and R-CI-002.
**Migration**: design.md DL-06.

### Requirement: Main is protected by a ruleset
**Reason**: the template keeps no specs; the GitHub settings are in `infra/README.md` checklist item 7 (G8).
**Migration**: design.md DL-07.

### Requirement: Release checks run before the deploy and fail closed
**Reason**: the template keeps no specs; the checks are in `infra/README.md` (Release, Deploy) and `docs/standards/security.md`.
**Migration**: design.md DL-08.

### Requirement: Only humans push release tags
**Reason**: the template keeps no specs; the rule is in `AGENTS.md` §7, `ARCHITECTURE.md` §6 and `infra/README.md`.
**Migration**: design.md DL-09.

### Requirement: Prod and release tags are restricted in GitHub
**Reason**: the template keeps no specs; the GitHub settings are in `infra/README.md` checklist items 2 and 8.
**Migration**: design.md DL-10.

### Requirement: Deploys require a confirmation
**Reason**: the template keeps no specs; the rule is in `ARCHITECTURE.md` §6 (G7) and `infra/README.md` (Deploy step 0).
**Migration**: design.md DL-11.

### Requirement: Destructive targets use the same confirmation
**Reason**: the template keeps no specs; the standing rule is in `ARCHITECTURE.md` §6 (G7).
**Migration**: design.md DL-12.
