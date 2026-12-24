## ADDED Requirements

### Requirement: Deploys require a confirmation
The `deploy` make target SHALL require a confirmation for every environment, before any file is read or any host is contacted. At a terminal it SHALL ask the person to type the environment name and abort unless the typed text matches exactly. Without a terminal it SHALL run only when `CI=true`, and refuse otherwise. The confirmation is an accident guard, not an approval step: it adds no reviewer to `prod` and does not change who may release (ADR 0001).

#### Scenario: Person types the right name
- **WHEN** a person runs `make deploy` at a terminal and types the environment name
- **THEN** the deploy proceeds

#### Scenario: Person types a wrong name or nothing
- **WHEN** a person runs `make deploy` at a terminal and types anything other than the environment name
- **THEN** the command exits with a non-zero status and no host is contacted

#### Scenario: No terminal and not CI
- **WHEN** `make deploy` runs without a terminal and `CI` is not `true`
- **THEN** the command is refused with a non-zero status and no host is contacted

#### Scenario: Deploy in GitHub Actions
- **WHEN** a workflow run calls `make deploy` on a runner, which has no terminal and sets `CI=true`
- **THEN** the deploy proceeds with no prompt, and the release runs with no approval step

### Requirement: Destructive targets use the same confirmation
Any make target that applies infrastructure changes, destroys infrastructure or data, or promotes an image to prod MUST use the same confirmation as `deploy`, with an expected word that names the action and environment.

#### Scenario: Future destructive target
- **WHEN** such a target runs without a terminal and without `CI=true`
- **THEN** it is refused before changing anything
