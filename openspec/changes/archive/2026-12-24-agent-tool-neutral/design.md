# Design

Records the design behind `proposal.md`. Decision text lives in ADR 0002 (agent-free repository) and ADR 0003
(confirmation, `docs/adr/0003-deploy-confirmation.md`), and in the registry. This file does not restate
them beyond what the tasks need. Lane L: every artifact is used.

## D1. Delete tool adapters and generated OpenSpec tool files

`git rm -r .opencode opencode.json` removes 22 tracked files: 9 role adapters, 6 `opsx-*` commands, 6 `openspec-*` skills
and `opencode.json`. Nothing else references them except the harness (D2) and the docs listed in tasks 2.x and 3.x. The skip
list entries `.opencode/skills` and `.opencode/commands` in `docs.go` go with them.

Personal OpenCode configuration on a developer's machine (`~/.config/opencode/`) is not touched by this change.

## D2. Harness: R-AGENT-002 is removed, not replaced

Owner answer: no forbidden-path check. Changes, in one commit because R-DOC-002 compares code and the validation table:

| File | Change |
|---|---|
| `tools/harness/internal/check/check.go:59` | remove `{"R-AGENT-002", checkRoleAdapters}` |
| `tools/harness/internal/check/docs.go:79-89` | remove `checkRoleAdapters` |
| `tools/harness/internal/check/docs.go:33` | remove `.opencode/skills`, `.opencode/commands` from `skipDirs` |
| `tools/harness/internal/check/check_test.go:134` | remove the `.opencode/agents/*` fixture writes |
| `tools/harness/internal/check/check_test.go:319-320` | remove the two R-AGENT-002 cases |
| `docs/standards/validation.md:29` | remove the R-AGENT-002 row |
| `docs/standards/validation.md:31` | R-DOC-001 "generated tool files … are skipped" → "archived changes and vendored or generated folders are skipped" |

Kept: `Roles` (`docs.go:23`) is still used by R-AGENT-001. Rule count drops from 26 to 25; `make harness-test` keeps the 80 %
gate. Verification: `grep -rn "R-AGENT-002" --exclude-dir=.git --exclude-dir=archive .` returns only ADR 0002, the
changelog and `openspec/changes/**`.

## D3. No `.gitignore` entries for tool files

Owner decision 5. The earlier list (twelve paths) is dropped, and `.gitignore` is not changed. Reasons: an ignore list is
a safety net that does not stop `git add -f` and does not untrack files, and it would be the only enforcement of a rule
the owner chose to leave to review. A committed tool file is caught by review: the reviewer runs the `git ls-files` check
in task 7.1, and the security-reviewer confirms it in task 6.1. The `.gitignore` file stays as it is.

## D4. Confirmation for every deploy and future destructive targets

**Problem.** The `ask` rules in `.opencode/agents/devops.md` (`tofu apply*`, `tofu destroy*`, `*promote*`) go with the adapters.
Those targets do not exist yet (Q6). The real dangerous action is `make deploy` (Makefile, for dev and prod), which CI
runs on merge (`main.yml`, dev) and on a tag (`release.yml`, prod, ADR 0001) and which an operator may run by hand
(`infra/README.md`).

**Design (owner decisions 1, 2, 4).** One script, `scripts/confirm.sh <expected>`, used by `make deploy` and by every
future destructive or prod-affecting target:

```sh
#!/bin/sh
# Confirmation for deploys and destructive make targets (ADR 0003). Usage: confirm.sh <expected>
# At a terminal: the person types <expected>. Without one: runs only when CI=true (set by GitHub Actions).
# Limit: anything can set CI=true. This guards against typos and accidents; it is not a security control.
set -eu
expected=${1:?usage: confirm.sh <expected>}
if [ -t 0 ]; then
  printf 'Type %s to continue: ' "$expected" >&2
  IFS= read -r answer || answer=
  [ "$answer" = "$expected" ] || { echo "confirm: aborted, '$expected' was not typed" >&2; exit 1; }
  exit 0
fi
[ "${CI:-}" = true ] && exit 0
echo "confirm: no terminal and CI is not true; refusing to run '$expected'" >&2
exit 1
```

- `make deploy` calls it right after the existing usage check and before `infra/deploy/deploy.sh`, with `$(ENV)` as the
  expected word. No file is read and no host is contacted before the confirmation. Shape (devops writes the final form):
  `@sh scripts/confirm.sh "$(ENV)"`.
- The expected word is the environment name for deploys (`dev` or `prod`); future targets pass a word that names the
  action and environment (for example `destroy-dev`), so the person types what they are about to do.
- Workflows need no change: `_deploy.yml` runs `make deploy` on a GitHub runner, which has no terminal and sets `CI=true`.
  The release run and the dev run therefore pass without a prompt. No `CONFIRM` value is passed anywhere.
- A person at a terminal running `make deploy` by hand (dev or prod, for example a rollback) must type the environment name.
- A prompt is not an approval step (ADR 0001, `proposal.md`).

**What the guard is and is not.** An accident and typo guard for people. A process that sets `CI=true` passes it, and an
agent's shell usually has no terminal, so an agent must set the variable on purpose. This is a recorded accepted risk
(`security.md`), not a control. Real protection stays where it was: who can push tags (`release.yml`, the `prod`
environment rule) and the SSH key that lives only in the GitHub environment.

**Alternatives rejected.**
- A required `CONFIRM=<value>` argument: a script or an agent can copy it in one line, and it adds nothing a prompt does not.
- Refuse unless running in CI only (no prompt at all): blocks the manual rollback path that `infra/README.md` documents.
- A harness rule that greps the Makefile for the script call: text matching is brittle and says little. Behavior is tested
  instead (tests in task 3.4 and checks in task 5.2).

**Test seams.** The test runs the script under a pseudo-terminal for the two terminal cases and without one for the other
two, and builds the child environment explicitly (`CI` removed unless the case sets it), so a `CI=true` developer shell or
CI runner cannot change the result.

## D5. Review independence and handoffs without an agent tool

- **Roles are hats.** One person or one session may run the producing roles in sequence (architect, planner, implementer,
  devops). Each step still writes its handoff.
- **Verification roles** (test-engineer, security-reviewer, reviewer, documentation) start in a **new session** or are run
  by **a different person** than the one who produced the change. Without tool isolation, this is the only independence
  the flow has (owner decision 6).
- **Handoff field.** The handoff format in `docs/agents/README.md` gains a field, required for those four roles:
  `independent: new session | other person (<name>)`. A verification handoff without it is returned by the orchestrator.
  The reviewer checks it for every change.
- **Where handoffs live.** Chat is not evidence. A handoff goes into the change's `tasks.md` (under the task it closes) or the
  pull request description. This keeps the repository as the memory (AGENTS §3) for humans with no agent.
- **Without an agent tool** (new section in `docs/agents/README.md`, not a new file: R-AGENT-001 rejects unknown files in
  `docs/agents/`): read `AGENTS.md` §1, your role file and the lane; run the flow in order with `make` and the `openspec`
  CLI; record handoffs as above; stop at owner gates.

## D6. Security standard edits (architect; reviewed by the security-reviewer)

Two rows added to "Known accepted risks" in `docs/standards/security.md`; nothing removed:

1. **Per-role file and shell permissions are not enforced by any tool (ADR 0002).** Mitigation: roles are conventions;
   handoff evidence and review; the four verification roles run in a new session or by another person, and the handoff says
   which. Owner accepted the loss on 2026-12-24. Revisit trigger: ADR 0002.
2. **A deploy needs a typed environment name at a terminal, or `CI=true`. The check guards against accidents only: any
   process that sets `CI=true` passes it, including an agent.** Mitigation: the SSH key and the prod secrets exist only in
   the GitHub environment; the release path runs after the tag checks; "agents never push tags or trigger prod deploys" stays
   an agent rule (existing risk row). Revisit trigger: ADR 0003.

The "Security review triggers" table is unchanged. "Deploy scripts" already covers `scripts/confirm.sh` and the Makefile
deploy path.

## D7. OpenSpec through the CLI only

`CONTRIBUTING.md` lines 62–67 and `docs/standards/new-product.md` line 27 document this flow (verified with the installed
`openspec` 1.14.1; this change was created with the same commands):

1. Explore (optional): no command; talk it through, then propose.
2. Propose: `openspec new change <name> --description "<text>"`. Write `proposal.md`, `specs/<capability>/spec.md`,
   `design.md` (lane L) and `tasks.md`. Artifact guidance: `openspec instructions <artifact> --change <name>`. Check:
   `openspec status --change <name>` and `openspec validate <name> --strict`.
3. Approve: owner (lanes M and L).
4. Apply: work through `tasks.md`; `openspec instructions apply --change <name>` prints the apply context.
5. Check: `make check`. Review, then:
6. Archive: `openspec archive <name> --yes` merges the delta specs; then `make spec-validate`.

Do not run `openspec init` or `openspec update` in this repository: they write tool-specific instruction files. If one must
run, use `--tools none` and check `git status` before committing. No generated tool command or skill files are committed.

## D8. Acceptance mechanics for ADR 0002, ADR 0003 and the registry

- **Before approval (architect, drafts only):** amend ADR 0002 (independence D5, risk wording D6, no harness rule and no
  ignore entries). Draft ADR 0003 (confirmation D4). Both stay `proposed`. Registry D-0003 `proposed` with
  `planned_enforced_by: [scripts/confirm.sh, Makefile]`; index rows for both; changelog lines as `proposed`.
- **On approval (architect):** both ADRs `- Status: accepted`; index rows accepted; registry D-0002 and D-0003 `accepted`;
  D-0002 and P-0003 `enforced_by: []` (review only: no mechanical enforcement remains); D-0003 keeps
  `planned_enforced_by` until the script and Makefile exist (R-REG-004 checks only `enforced_by`); changelog line dated the
  approval; one line that "reviewer agent" in ADR 0001 and P-0002 means the reviewer role, performed by an agent or a person
  (no accepted text changed).
- **After implementation (architect, last group):** D-0003 moves `planned_enforced_by` to `enforced_by`
  (`scripts/confirm.sh`, `Makefile`); ADR 0003 "Enforced by" section updated to match. Verify: `make harness`.

## D9. How tools pick up AGENTS.md (verified 2026-12-24)

Source: https://code.claude.com/docs/en/memory, fetched 2026-12-24. Claude Code v2.1.277 and later reads `AGENTS.md` by
default, but only when no `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md` exists in the working directory or above it.
Then it reads every `AGENTS.md` on the path at launch, and a subdirectory's `AGENTS.md` when it opens a file there (only if
that subdirectory has none of the three `CLAUDE.md` files). `~/.claude/CLAUDE.md` and `~/.claude/rules/` do not block it.

Consequences, recorded in the standard (task 3.9, implementer):
- The repository commits **no `CLAUDE.md` shim**. It would stop Claude loading the five scoped `AGENTS.md` files
  (`apps/`, `contracts/`, `infra/`, `services/`, `templates/go-service/`).
- Personal Claude notes go in `~/.claude/CLAUDE.md` or `~/.claude/rules/`, not in a repository `CLAUDE.local.md`. A
  `CLAUDE.local.md` or `CLAUDE.md` in the repository, even if no one commits it, silently stops `AGENTS.md` loading for that
  person. Alternative for a person who keeps one: set **Project instructions** to `claude-md-and-agents-md` in `/config`.

## Alternatives considered (change level)

- Keep the adapters as optional thin files: rejected by the owner ("remove them all").
- Keep R-AGENT-002 against a different path set: rejected by the owner (drop it; rely on review).
- Ignore entries for tool files (the earlier D3 list): rejected by the owner (review only).
- Separate OpenSpec capability for the confirmation: rejected; it is a delivery behavior, so it belongs in `delivery`.
- Put the confirmation decision inside ADR 0002: rejected by the owner (separate ADR 0003).

## Risks to watch during implementation

- R-DOC-002 fails if the rule code and the `validation.md` table diverge: change them in one commit.
- R-AGENT-001 rejects any new file in `docs/agents/`: the "Without an agent tool" section goes into `README.md`.
- The script's messages must not print secret values (it prints only the expected word).
- Spec text must not name tools (`openspec/config.yaml` rule): specs say "agent tool", never "OpenCode" or "Claude".
- Strict validation rejects requirement texts over 500 characters: keep each requirement short and put detail in scenarios.
