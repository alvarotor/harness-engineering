## RENAMED Requirements

- FROM: `### Requirement: Tags release to prod after approval`
- TO: `### Requirement: Tags release to prod`

## MODIFIED Requirements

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

## REMOVED Requirements

### Requirement: Release checks run before approval and fail closed
**Reason**: prod releases have no approval step (D-0001), so the checks cannot run "before approval".
**Migration**: replaced by "Release checks run before the deploy and fail closed" (same checks, now ordered before the deploy job).

## ADDED Requirements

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
