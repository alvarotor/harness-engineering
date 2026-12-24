# delivery Specification

## Purpose
Defines how changes are checked, built once and promoted from dev to prod: pull request checks, merge-to-dev deploys, tag-based prod releases pushed by developers with write access (no approval step; agents never push release tags), pinned host keys and pinned workflow dependencies.

## Requirements

### Requirement: Pull requests are checked and scanned
Every pull request SHALL run repository validation and the Compose merge check. For each changed deployable, the workflow MUST run that deployable's `lint`, `test` and `image` make targets and a scan of the built image. The pull request MUST also run a secret scan of the git history and a vulnerability check of the Go code. A failure of any blocking check MUST make the pull request check fail. Third-party image vulnerabilities MUST be reported but MUST NOT block.

#### Scenario: Changed deployable
- **WHEN** a pull request changes files under a deployable
- **THEN** the workflow runs that deployable's lint, test and image targets and scans its image

#### Scenario: Documentation-only change
- **WHEN** a pull request changes no deployable
- **THEN** the workflow runs repository validation and the scans, and no deployable target

#### Scenario: Secret committed
- **WHEN** a pull request adds a secret to the repository history
- **THEN** the secret scan fails the pull request check

#### Scenario: Vulnerable Go dependency
- **WHEN** a Go module reachable from the code has a known vulnerability
- **THEN** the vulnerability check fails the pull request check

#### Scenario: Third-party image with a known vulnerability
- **WHEN** a third-party image pinned in Compose has a known vulnerability
- **THEN** the report shows it and the pull request check is not blocked

### Requirement: Merges publish once and deploy to dev
A merge to main SHALL build every deployable image once, scan it, and publish it tagged with the git commit SHA. An image that fails the scan MUST NOT be published. Publishing MUST be the only job that holds package write permission, and it MUST run only from the main workflow. After publishing, the dev environment MUST be deployed with that commit SHA. While the dev environment has no deploy host configured, the deploy steps MUST be skipped and the workflow MUST succeed.

#### Scenario: Merge with dev host configured
- **WHEN** a commit is merged to main and the dev host is configured
- **THEN** each image is built once, scanned, published tagged with the commit SHA, and dev runs those images

#### Scenario: Image fails the scan
- **WHEN** a built image has a fixable high or critical vulnerability
- **THEN** the image is not published and dev is not deployed from that commit

#### Scenario: Dev host not configured
- **WHEN** a commit is merged to main and the dev environment has no deploy host configured
- **THEN** the images are still published, the deploy steps are skipped, and the workflow succeeds

### Requirement: Tags release to prod
A tag `vX.Y.Z` on a main commit SHALL deploy to prod with no approval step: pushing the tag is the release decision, made by a person with write access to the repository. The release MUST deploy the image digests published for that commit without rebuilding them. Rollback MUST be done by re-running the release for an earlier tag.

#### Scenario: Tag on a main commit
- **WHEN** a developer with write access pushes a `vX.Y.Z` tag that points to a commit on main
- **THEN** the release deploys the digests published for that commit, with no approval step

#### Scenario: Prod not configured
- **WHEN** a tag on main is released and the prod environment has no deploy host configured
- **THEN** the deploy steps are skipped and the workflow succeeds

#### Scenario: Rollback
- **WHEN** a developer needs to return prod to an earlier release
- **THEN** the developer re-runs the release for the earlier tag, which deploys that tag's commit digests

### Requirement: Deploy host keys are pinned
Once a deploy host is configured, the deploy SHALL verify the host's SSH key against the known-hosts entries configured in the environment (`DEPLOY_KNOWN_HOSTS`) with strict host key checking. It MUST NOT trust a key on first use. When the host key is not configured, the deploy MUST fail without sending any secret or file to the host.

#### Scenario: Host key is not configured
- **WHEN** a deploy runs with a deploy host but without `DEPLOY_KNOWN_HOSTS`
- **THEN** the deploy fails before any secret or file is sent, and names the missing variable

#### Scenario: Host key does not match
- **WHEN** the host presents a key that does not match the configured known-hosts entry
- **THEN** the deploy fails and sends nothing further to the host

### Requirement: Deploy secrets are files on the host
The deploy SHALL write each deploy secret to its own file with mode `0600` under the deploy user's home on the host, and the release env file SHALL hold only image digests and non-secret values. Secret values MUST NOT be passed on the command line or written into the release env file. The secret files and the runner copy MUST be removed after the deploy step.

#### Scenario: Secret handed to the deploy
- **WHEN** the deploy receives a secret entry
- **THEN** the value is written to its own `0600` file under the host secrets directory (`~/harness-engineering/secrets`)

#### Scenario: Runner cleanup
- **WHEN** the deploy step ends, successfully or not
- **THEN** the runner's copies of the SSH key and the release env file are removed

### Requirement: Workflow dependencies are pinned and permissions are declared
Every action referenced by a workflow, except local reusable workflows in the same repository, SHALL be pinned to a full commit SHA. Every workflow SHALL declare `permissions:`. No `run:` script MUST interpolate a `${{ }}` expression; values reach scripts through `env:`. Repository validation MUST fail when an action is not pinned (R-CI-001) or when a workflow lacks `permissions:` or interpolates an expression in `run:` (R-CI-002).

#### Scenario: Action referenced by tag
- **WHEN** a workflow references an action by a version tag instead of a full commit SHA
- **THEN** repository validation fails and names the workflow and the action

#### Scenario: Workflow without permissions
- **WHEN** a workflow file does not declare `permissions:`
- **THEN** repository validation fails and names the workflow

#### Scenario: Expression in a run script
- **WHEN** a `run:` script contains `${{ }}`
- **THEN** repository validation fails and names the workflow and the step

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

### Requirement: Release checks run before the deploy and fail closed
A tag that is not `vX.Y.Z` or does not point to a main commit SHALL fail before the deploy job starts and deploy nothing. The digest lookup MUST fail closed when an image or its digest is missing, before any file is written or the host is contacted. These checks run from the tagged commit's workflow file, so they are a fast fail against mistakes, not a security gate: whoever can push a tag can change them.

#### Scenario: Tag not on main
- **WHEN** a `vX.Y.Z` tag points to a commit that is not on main and the workflow file at that commit is unchanged
- **THEN** the release fails before the deploy job starts and deploys nothing

#### Scenario: Image missing
- **WHEN** the release finds that an image for the commit is not published
- **THEN** the deploy fails before it writes the release env file or contacts the host

### Requirement: Only humans push release tags
Agents MUST NOT push release tags or trigger prod deploys. When asked to release, an agent SHALL prepare the release (tag name and main commit) and stop; a human pushes the tag, and that act is the approval.

#### Scenario: Agent asked to release
- **WHEN** an agent is asked to release to prod
- **THEN** it prepares the release (tag name and main commit) and stops; a human pushes the tag

### Requirement: Prod and release tags are restricted in GitHub
The prod environment SHALL accept deployments only from tags matching `v*.*.*` and SHALL have no required reviewers. Anyone with write access MAY create a release tag, but only repository admins MAY move or delete one. These are GitHub settings: the owner MUST set them by hand, and repository validation cannot enforce them.

#### Scenario: Branch run asks for prod
- **WHEN** a workflow run triggered by a branch, not by a `v*.*.*` tag, references the prod environment
- **THEN** GitHub refuses the deployment and the run gets no prod secrets

#### Scenario: Non-admin moves a release tag
- **WHEN** a person without admin rights moves or deletes an existing `vX.Y.Z` tag
- **THEN** GitHub rejects the push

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
