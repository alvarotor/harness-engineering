# 0003. Confirmation before every deploy: typed environment name at a terminal, CI only without one

- Status: accepted
- Source: user
- Date: 2026-12-24
- Adds a rule for `make deploy` in the release and manual deploy path (no earlier ADR). It is the replacement for the tool
  "ask" guards that [ADR 0002](0002-agent-free-repository.md) removes. It is not an approval step (see Decision 4).

## Context

The per-role tool permissions in `.opencode/agents/devops.md` asked the person before `tofu apply`, `tofu destroy`,
`*promote*` and before `make` shell commands. ADR 0002 removes them. Of those actions, only `make deploy` exists today.
It runs for `ENV=dev` on every merge to `main` and for `ENV=prod` on every release tag ([ADR 0001](0001-prod-release-by-developers.md)).
A person can also run it by hand (`infra/README.md`). A wrong environment name or a mistyped command reaches a real host
with no check.

ADR 0001 removed the prod approval step. The owner wants protection against an accidental deploy, without a second
person in the loop and without a bypass that is easier to use than the check itself.

## Decision

1. **Every deploy confirms.** `make deploy` asks for confirmation for `ENV=dev` and for `ENV=prod` alike.
2. **How it confirms:**
   - **With a terminal attached**, `make deploy` names the target environment and asks the person to type it. The answer
     must equal the environment name (`dev` or `prod`). Anything else, including an empty answer, aborts before any file
     is read and before the host is contacted. This applies whatever `CI` is set to.
   - **Without a terminal**, the deploy runs only if `CI=true`. GitHub Actions sets it automatically, so the workflows
     need no change.
   - **Without a terminal and without `CI=true`**, the deploy is refused (fail closed).
   - **Known limit:** anything can set `CI=true`: a person, a script or an agent. The check is a guard against accidents
     and typos. It is not a security control. The real controls stay as they are: who can push release tags (ADR 0001,
     environment `prod` limited to tags `v*.*.*`) and the deploy key, which lives in the GitHub environment.
3. **Standing rule for future targets.** Any target that applies infrastructure, destroys infrastructure or data, or
   promotes an image to prod must confirm the same way: a terminal prompt, `CI=true` without a terminal, refused
   otherwise. No such target exists yet (Q6). The rule binds their authors and is checked in review. It is recorded here
   and in `ARCHITECTURE.md` §6.
4. **Not an approval step.** ADR 0001 and P-0002 say there is no approval step on the release path. This confirmation
   does not change that. It records no approval: no one else signs off, no reviewer is added to the environment `prod`,
   and CI passes the check on every run because it sets `CI=true`. The prompt asks "is this the environment you mean?",
   not "may this deploy happen?". Nothing in ADR 0001 or P-0002 is changed.

## Consequences

- A manual deploy costs one extra typed word. A release tag and a merge to `main` run unchanged.
- A script that runs `make deploy` without a terminal must set `CI=true` on purpose. That setting is visible in the
  command, and it is the accepted gap in Decision 2.
- The accepted risk is recorded in `docs/standards/security.md`: anyone or any agent with a checkout and a deploy key can
  set `CI=true` and deploy. Mitigations are the existing controls named in Decision 2.
- No harness rule checks the Makefile text. The behaviour is tested on the `make deploy` target (test-engineer), and the
  reviewer checks the standing rule for new targets.
- Dev deploys confirm too. This is one more guard on a low-risk environment, accepted by the owner.

## Alternatives considered

- **A required argument** (`CONFIRM=prod`): rejected. A typed argument is copied from a command and passed by habit,
  whereas the prompt asks the person to type the name at the moment of the deploy.
- **Refuse unless `GITHUB_ACTIONS` is set**: rejected. It is an environment variable, as easy to fake as `CI`, and it
  blocks the manual path that `infra/README.md` documents for rollback.
- **Prompt only, no `CI=true` path**: rejected. The release path runs in CI, which has no terminal.
- **Prod only**: rejected by the owner. Dev and prod use the same target and the same mistake is possible in both.
- **A harness rule that greps the Makefile**: rejected. Text matching is brittle and says little about behaviour.

## Revisit trigger

- A deploy goes to the wrong environment because a script set `CI=true`, or the team needs a control that does not depend
  on an environment variable (for example a second person's approval). Write a new ADR that supersedes this one.
- The first infrastructure or promote target is added (Q6). Its author follows Decision 3; confirm the pattern in that
  change's ADR if it differs.

## Enforced by

`scripts/confirm.sh` (the prompt, the `CI=true` path and the refusal) and the `Makefile` `deploy` recipe, which runs
`scripts/confirm.sh "$(ENV)"` before `infra/deploy/deploy.sh`. Tests: `tools/harness/internal/deploy/confirm_test.go`.
Documents that state the rule: `ARCHITECTURE.md` §6, `infra/README.md`,
`docs/standards/security.md` (accepted risk), `openspec/specs/delivery`.
