## ADDED Requirements

### Requirement: Main is protected by a ruleset
The GitHub ruleset of a product repository's `main` branch SHALL require a pull request and the `check` and `security` status checks of the `pr` workflow, with zero required approving reviews and no bypass for any actor, admins included. These are GitHub settings, not repository files: the owner MUST set and verify them by hand, and repository validation cannot enforce them.

#### Scenario: Direct push to main
- **WHEN** any user, including an admin, pushes a commit directly to `main`
- **THEN** GitHub rejects the push, and the change MUST go through a pull request

#### Scenario: Pull request without passing checks
- **WHEN** a pull request to `main` has not passed `check` and `security`
- **THEN** it cannot be merged, and no second approval is needed because the required approving review count is zero

#### Scenario: Ruleset not set yet
- **WHEN** the owner has not set the ruleset on a product repository
- **THEN** the owner is asked to complete the GitHub setup step of the product checklist before the first production release

### Requirement: Prod releases wait for the owner
The `prod` GitHub environment SHALL require the owner as reviewer, with self-review prevention off. Until Q9 is answered, the owner SHALL be the only prod reviewer. The owner MUST set this by hand, and repository validation cannot enforce it.

#### Scenario: Solo owner approves a production release
- **WHEN** the owner pushes a tag `vX.Y.Z` on a `main` commit and the release waits at the `prod` environment
- **THEN** the owner can approve it, because self-review prevention is off, and no other person is required

#### Scenario: Second maintainer appears
- **WHEN** a second person gets push access to the repository
- **THEN** Q9 MUST be answered by the owner before that person is added as a prod reviewer
