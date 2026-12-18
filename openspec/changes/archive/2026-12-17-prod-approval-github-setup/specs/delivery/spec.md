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
