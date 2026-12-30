# Contributing

This repository is built by humans and AI agents following the same rules. Start with
[`AGENTS.md`](AGENTS.md): precedence, memory protocol and roles.

## License and outside contributions

Licensed under the [Apache License 2.0](LICENSE) (attribution in [`NOTICE`](NOTICE)): anyone may copy, use, modify
and redistribute this template. Pull requests from anyone are welcome and follow the same lanes, checks and owner
approvals as any other change. A contributor without write access is not an owner: a developer with write access
approves their gated items. By submitting a contribution you agree it is licensed under Apache-2.0 (section 5 of
the license).

## Prerequisites

Supported developer environments: **macOS, Linux, and Termux**. The diagnostic needs `git` and a POSIX shell; Make and the tools below are needed for repository commands:

```sh
git clone <repo> && cd <repo>
./scripts/bootstrap.sh      # prints missing tools and setup guidance; use this when make itself is missing
make doctor                 # same diagnostic, through make
```

[`scripts/bootstrap.sh`](scripts/bootstrap.sh) is diagnostic-only: it does not install packages, download
tools, or invoke package managers. Install tools yourself, or ask an AI agent to install them with your
approval, then use `make doctor` to check their presence and `make check` to run repository validation.
The bootstrap identifies Termux before generic Linux and, on Termux, prints `pkg install make` without calling `pkg`;
`make doctor` names each missing command and exits non-zero; neither installs anything.

| Step | How |
|---|---|
| Make | macOS: `xcode-select --install`; Linux: use the distribution package manager (for example, `sudo apt-get install -y make` or `sudo dnf install -y make`); Termux: `pkg install make`. No private Make copy is installed. |
| Go | Install through your OS package manager; Termux: `pkg install golang`. Make targets set `GOTOOLCHAIN=local`, so Go never downloads another toolchain implicitly. |
| Node.js | Install through your OS package manager; Termux: `pkg install nodejs-lts`. |
| buf, golangci-lint, OpenSpec | Install using the tools' documented setup for your OS. These tools are not version-pinned by the repository. |
| Docker + Compose v2 | Docker Desktop is for macOS; Docker Engine is for Linux. Availability in Termux is not guaranteed. |
| verify | `make doctor` checks that `make`, `go`, `node`, `buf`, `golangci-lint`, `openspec`, and `docker compose` are present, with setup guidance for each missing one. It does not compare versions. |

Agents must follow the approval gate in [`AGENTS.md`](AGENTS.md#9-commands): offer to install missing
user-space tools and wait for owner approval before running any installer. Running the diagnostic does
not approve an install.
Termux support covers bootstrap and Make targets whose host dependencies are available. The full
`make check` and Compose workflow require the listed tools and Docker Compose; their availability on
Android is not guaranteed.

## Daily commands

| Task | Command |
|---|---|
| Run every repository validation (before every handoff) | `make check` |
| Start the local stack (waits until healthy; port 80 must be free) | `make up` |
| Stop it (volumes are kept) | `make down` |
| Status and logs | `make ps`; `make logs` (all services) or `make logs SERVICE=<name>` |
| Validate the Compose merges | `make compose-config` |
| Rename the project slug (once, in a new product repository) | `make rename slug=<kebab-case>` |
| New backend service (lane L: needs Q1 answered and a `planned` catalog entry first) | `make new-service name=<kebab-case>` |
| Check the service template still builds and tests | `make template-test` |
| Release to prod (`vX.Y.Z` on a `main` commit; a human with push access pushes it, never an agent; no approval step, [`ARCHITECTURE.md` §6](ARCHITECTURE.md#6-delivery-and-environments)) | `git tag vX.Y.Z && git push origin vX.Y.Z` |

GitHub Actions setup (secrets, environments, branch protection) and the deploy and rollback steps are in
[`infra/README.md`](infra/README.md). Run `make check` before every handoff.

## Change workflow

1. **Explore** (optional): talk the idea through first; no command needed.
2. **Propose:** `openspec new change <name> --description "<text>"`, then write `proposal.md`, delta `specs/`,
   `design.md` (when needed) and `tasks.md`. Artifact guidance: `openspec instructions <artifact> --change <name>`.
   Check with `openspec status --change <name>` and `openspec validate <name> --strict`.
   Rules for these artifacts are in [`openspec/config.yaml`](openspec/config.yaml).
3. **Approve:** the owner approves the proposal (lanes M and L).
4. **Apply:** `openspec instructions apply --change <name>` prints the apply context; implement the tasks in order. Each
   task group lands its own tests and docs.
5. **Check:** `make check` must pass locally.
6. **Review:** the reviewer role (code and design; in lane M also docs) is the code-quality gate before merge; review
   between people is optional. Lane L adds the test-engineer, the security-reviewer when a security trigger matches, the
   documentation role, and the owner for gated items.
7. **Archive:** `openspec archive <name> --yes` merges the delta specs into `openspec/specs/`, then `make spec-validate`. No owner approval needed.

Do not run `openspec init` or `openspec update` in this repository: they write tool-specific instruction files. If one must
run, use `--tools none` and check `git status` before committing. No generated tool command or skill files are committed.

Every request runs in a lane ([`AGENTS.md` §6](AGENTS.md#6-lanes)). Lane S (no observable
behavior change) skips OpenSpec but still runs `make check`.

## Changing a rule or a decision

The template's starting rules live in `ARCHITECTURE.md`, `docs/standards/` and the `AGENTS.md` files. Each product is its
own repository created from this template ([`docs/standards/new-product.md`](docs/standards/new-product.md)); a product
starts with empty records (no ADRs, decisions or preferences) and numbers its decisions from `D-0001`.

**Changing a starting rule** (for example another default library): open an OpenSpec change that records the new
choice as a decision (registry entry + ADR when architectural) and updates the rule's file in the same change.

**Template only:** in the template, the section "Template only: Changing the template" below replaces the "Changing a starting rule" paragraph above.

**Changing an accepted decision.** Accepted decisions are stable on purpose. To change one:
1. Open an OpenSpec change named `supersede-d-NNNN-<topic>`. Its proposal includes a **Decision change** section:
   the old decision, the new one, why, and what is affected.
2. Write a new ADR with `Supersedes: NNNN`. Set the old ADR's status to `superseded`; don't change its decision text.
3. In `docs/decisions/`:
   - set the old entry to `status: superseded` with `superseded_by: D-XXXX` and move it to `history.yaml`
   - add the new entry to `registry.yaml`
   - add a `changelog` line in `history.yaml`
4. Update everything in the old entry's `enforced_by` and `planned_enforced_by`: standards, templates,
   harness rules, agent instructions, catalog, and existing services.
5. `make check`, then owner approval, then merge.

**Scoped exceptions** (one service differs from a default) do not supersede a decision. For a non-default language,
record a decision with `scope: services/*` (or `apps/*`), the `default_language` and an `exceptions` entry with a
reason, through a change the owner approves.

## Template only: Changing the template

The template keeps no decision records, no specs and no archived changes. A change to a template rule:

1. Open an OpenSpec change with `skip_specs: true` in its `.openspec.yaml` (next to `schema: spec-driven`). A template
   change has no spec deltas; without `skip_specs`, `openspec validate --strict` fails ("must have at least one delta").
   The proposal's **Decision change** section names the rule text to edit (not an ADR).
2. Edit the starting rule files directly: `ARCHITECTURE.md`, `docs/standards/`, `AGENTS.md`, `docs/agents/`, and the
   harness rules together with `docs/standards/validation.md` (doc-rules-table).
3. Write no ADR, registry entry, changelog line or spec delta. `skip_specs: true` (step 1) keeps
   `openspec validate --strict` passing with no deltas.
4. Each new or changed rule carries a one-line "Why:" and, where a trigger to reconsider it exists, a one-line
   "Revisit when:".
5. The architect validates the rule edit: a task in the change's `tasks.md`, with the verdict in the architect's handoff
   on the pull request. This takes the place of the ADR review; the pull request keeps it after the change folder is
   deleted.
6. Review through the pull request, as in lanes M and L.
7. Retire the change: `openspec archive <name> --yes` (with `skip_specs: true` it exits 0 with a warning), then delete
   the archive folder in the same pull request. The template keeps no archive.
8. The pull request and git history are the record.

## Commits and branches

- [Conventional Commits](https://www.conventionalcommits.org/): `feat(core): …`, `fix(auth): …`, `docs: …`, `chore(harness): …`.
- One OpenSpec change per branch: `change/<change-name>`. Several people work in parallel, each on their own branch,
  and each approves their own proposals ([`AGENTS.md` §7](AGENTS.md#7-roles-and-approvals)).
- Two branches that record the same decision, answer the same open question or take the same ADR number meet at
  merge: the later pull request rebases, renumbers, and asks the other author when the decisions disagree.
  Why: parallel branches share no lock on decision IDs; the merge is where they meet.
- Never commit secrets, `.env` files with real values, or generated artifacts.

## Definition of Done

See [`docs/standards/definition-of-done.md`](docs/standards/definition-of-done.md).
