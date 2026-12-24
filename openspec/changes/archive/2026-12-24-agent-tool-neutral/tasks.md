# Tasks

Lane L. Full flow in `docs/agents/README.md`. Groups run in order, one at a time. Every verification task says which
command proves it. Verification roles (test-engineer, security-reviewer, reviewer, documentation) start in a new session
or are run by another person (design D5); their handoff says which.

## 0. Before owner approval (architect, then orchestrator)

- [x] 0.1 (architect) Amend the **draft** text of `docs/adr/0002-agent-free-repository.md` (status stays `proposed`):
  add the independence rule (design D5) and the two accepted-risk rows (design D6); remove the wording that depends on a
  harness rule or on ignore entries (R-AGENT-002 as enforcement, the `.gitignore` paths). Verify:
  `grep -n "gitignore\|git-ignored" docs/adr/0002-agent-free-repository.md` returns nothing; `make harness` passes.
- [x] 0.2 (architect) Draft `docs/adr/0003-deploy-confirmation.md` (status `proposed`, `source: user`, `Date: 2026-12-24`):
  the confirmation rule of design D4, its scope (every deploy; future destructive or prod-affecting targets), the limit
  (`CI=true`), the statement that it is not an approval step (ADR 0001), and a link to ADR 0002. Add the registry entry
  D-0003 (`status: proposed`, `enforced_by: []`, `planned_enforced_by: [scripts/confirm.sh, Makefile]`), the index row in
  `docs/adr/README.md`, and a changelog line in `history.yaml` marked proposed. Verify: `make harness` passes (R-REG-002, R-REG-003).
- [x] 0.3 (orchestrator) Present `proposal.md`, `design.md`, the delta specs, ADR 0002 draft and ADR 0003 draft to the owner.
- [x] 0.4 **Owner gate:** owner approves the proposal and both ADR texts. Not verifiable from the repository; record the
  approval date in `proposal.md` "Owner approval". Approved 2026-12-24.

## 1. Decision records (architect, first after approval)

- [x] 1.1 `docs/adr/0002-agent-free-repository.md`: `- Status: accepted`; "Enforced by" section says what is true (review
  only). Do not edit the decision text. Verify: `make harness` passes (R-REG-002).
- [x] 1.2 `docs/adr/0003-deploy-confirmation.md`: `- Status: accepted`; "Enforced by" says "planned until task 9.1".
  Verify: `make harness` passes (R-REG-002).
- [x] 1.3 `docs/adr/README.md`: rows 0002 and 0003 `accepted`. Verify: `make harness` passes (R-REG-003).
- [x] 1.4 `docs/decisions/registry.yaml`: D-0002 `status: accepted`, `enforced_by: []`, `planned_enforced_by` empty; D-0003
  `status: accepted`, `enforced_by: []`, `planned_enforced_by: [scripts/confirm.sh, Makefile]`; P-0003 `enforced_by: []`.
  Verify: `make harness` passes (R-REG-004 checks `enforced_by` paths only).
- [x] 1.5 `docs/decisions/history.yaml`: changelog line dated the approval (D-0002 and D-0003 accepted; P-0003 review-only
  enforcement); one line that "reviewer agent" in ADR 0001 and P-0002 means the reviewer role, performed by an agent or a
  person (no accepted text changed). Verify: `make harness` passes (R-REG-006).

## 2. Rules, role docs and standards (architect)

- [x] 2.1 `docs/agents/README.md`: rewrite lines 3–4 (no `.opencode` example; the role files are the only definition); the
  architect row (line 9) drops "agent adapters with owner approval"; add the handoff field
  `independent: new session | other person (<name>)` for test-engineer, security-reviewer, reviewer and documentation, and
  the rule that handoffs go into the change's tasks or the pull request, not chat; add the section "Without an agent tool"
  **in this file** (R-AGENT-001 rejects new files in `docs/agents/`). Verify: `make harness` passes (R-AGENT-001);
  `grep -n "opencode\|adapter" docs/agents/README.md` returns nothing.
- [x] 2.2 `docs/agents/architect.md:17`: drop the adapter bullet. Verify: `grep -n "adapter" docs/agents/architect.md` returns nothing.
- [x] 2.3 `docs/agents/orchestrator.md`: lines 16 and 23 say subagents are optional (any tool or person may run the roles);
  line 25 "No file edits" becomes a role convention (review catches a violation). Verify: `grep -n "subagent" docs/agents/orchestrator.md`
  shows only "optional" wording; `make harness` passes.
- [x] 2.4 `docs/agents/documentation.md:22`: drop "agent adapters" from the must-not list. Verify: `grep -n "adapter" docs/agents/documentation.md` returns nothing.
- [x] 2.5 `docs/agents/devops.md`: Allowed actions and Human approval state the confirmation (design D4): every
  `make deploy` runs `scripts/confirm.sh`; future IaC apply, destroy and prod promotion use the same confirmation.
  Verify: `grep -n "confirm" docs/agents/devops.md` finds both.
- [x] 2.6 `docs/agents/test-engineer.md`, `security-reviewer.md`, `reviewer.md`, `documentation.md`: the Handoff section names the
  `independent` field (design D5). Verify: `grep -ln "independent:" docs/agents/*.md` lists exactly these four files.
  Note 2026-12-24: after the test-engineer findings F3/F4 (architect, fixed), `reviewer.md` gained a Process pass and
  `docs/agents/README.md` the independence wording, so the grep now lists 5 files (these four plus `README.md`).
- [x] 2.7 `docs/standards/agent-tooling.md`: rewrite. Keep "Never required" and "Project tools"; personal configuration stays
  outside the repository; drop thin adapters, OpenCode paths, "Models per role", "Pin before sharing" and "Adding a tool".
  Verify: `grep -n -i "opencode\|adapter" docs/standards/agent-tooling.md` returns nothing.
- [x] 2.8 `ARCHITECTURE.md` §6: one bullet, the starting rule for the confirmation (every deploy and future destructive
  target; typed name at a terminal; `CI=true` otherwise; ADR 0003). The rule "Agents never push release tags" stays.
  Verify: `grep -n "ADR 0003\|confirm" ARCHITECTURE.md` finds the bullet.
- [x] 2.9 `docs/standards/security.md` "Known accepted risks": add the two rows of design D6. Remove nothing. Verify:
  `grep -c "^| " docs/standards/security.md` rises by two; `make harness` passes. Task 6.1 reviews them.
- [x] 2.10 `AGENTS.md`: §7 "The orchestrator is the default entry point" → "The orchestrator is the entry point". §8: two rows:
  "No tool-specific agent configuration committed; review checks it (ADR 0002)" and "`make deploy` and future destructive
  targets confirm before they run (ADR 0003)". Verify: `grep -n "default entry point" AGENTS.md` returns nothing; `make harness` passes.
  Note 2026-12-24: the implementer applied the architect's exact `AGENTS.md` text after a tool permission block stopped
  the architect's edit.
- [x] 2.11 `openspec/config.yaml` line 6: "AGENTS.md is already loaded." → "Read AGENTS.md first." Verify:
  `grep -n "already loaded" openspec/config.yaml` returns nothing; `openspec validate agent-tool-neutral --strict` passes.

## 3. Deletions, confirmation script, harness and developer docs (implementer)

- [x] 3.1 `git rm -r .opencode opencode.json`: 9 agents, 6 commands, 6 skills, `opencode.json`. Verify:
  `git ls-files .opencode opencode.json | wc -l` prints `0`.
- [x] 3.2 Harness (one commit, design D2): remove `checkRoleAdapters` (`docs.go:79-89`), its registration (`check.go:59`),
  the `.opencode/skills` and `.opencode/commands` skip entries (`docs.go:33`), the fixture writes (`check_test.go:134`) and
  the two R-AGENT-002 cases (`check_test.go:319-320`). Keep `Roles`. Verify: `make harness-test` passes with coverage
  ≥ 80 %; `make harness-lint` passes.
- [x] 3.3 `docs/standards/validation.md`: remove the R-AGENT-002 row (line 29); R-DOC-001 wording (line 31) no longer names
  generated tool files. Verify: `make harness` passes (R-DOC-002); `grep -rn "R-AGENT-002" --exclude-dir=.git --exclude-dir=archive .`
  returns only ADR 0002, `docs/decisions/history.yaml` and `openspec/changes/**`.
- [x] 3.4 `scripts/confirm.sh` (new, design D4), executable (`chmod +x`, git keeps the bit), with its tests in
  `tools/harness/internal/deploy/confirm_test.go` (same pattern as `deploy_test.go`). The test runs the script through
  `script` for the two terminal cases and without a terminal for the other two; it builds the child environment explicitly,
  removing `CI` unless the case sets it. Cases: (a) terminal, correct word → exit 0; (b) terminal, wrong word → exit 1,
  message names the expected word; (c) terminal, empty answer → exit 1; (d) no terminal, `CI` unset → exit 1, "refusing";
  (e) no terminal, `CI=true` → exit 0. Verify: `make harness-test` passes, coverage ≥ 80 %. Where `script` is missing, the
  terminal cases skip with a message (the handoff says so).
- [x] 3.5 `CONTRIBUTING.md` lines 62–67: replace `/opsx-*` with the CLI flow of design D7 (`openspec new change`, `openspec
  status`, `openspec instructions`, `openspec validate --strict`, `openspec archive <name> --yes`, `make spec-validate`);
  add the warning not to run `openspec init` or `openspec update` here. Verify: `grep -n "opsx" CONTRIBUTING.md` returns nothing.
- [x] 3.6 `docs/standards/new-product.md` line 27: `openspec-propose` → `openspec new change <name>` (CLI). Verify:
  `grep -rn "openspec-propose\|opsx" docs/ CONTRIBUTING.md README.md` returns nothing.
- [x] 3.7 `README.md` "Getting started": one line: any AI tool reads `AGENTS.md`; humans follow `docs/agents/README.md`.
  Verify: `grep -n "AGENTS.md" README.md` shows the line.
- [x] 3.8 `TODO-next-day.md`: remove item 4 (Copilot adapters); renumber 5–7 to 4–6. Verify: `grep -n "^## " TODO-next-day.md`
  shows 2 to 6 with no "adapters".
- [x] 3.9 `docs/standards/agent-tooling.md`: after task 2.7, add a section "How tools read AGENTS.md" of 2–3 lines (design D9):
  Claude Code v2.1.277+ reads `AGENTS.md` (root and scoped) only when no `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`
  is in the working directory or above; the repository therefore commits no `CLAUDE.md` shim; personal notes go in
  `~/.claude/CLAUDE.md` or `~/.claude/rules/`, not a repository `CLAUDE.local.md`, or set Project instructions to
  `claude-md-and-agents-md` in `/config`; source https://code.claude.com/docs/en/memory (fetched 2026-12-24). Verify:
  `grep -n "AGENTS.md" docs/standards/agent-tooling.md` shows the section; `make harness` passes.
- [x] 3.10 Implementer documents its own work: `validation.md` (3.3), `CONTRIBUTING.md` (3.5), `new-product.md` (3.6),
  `README.md` (3.7), `TODO-next-day.md` (3.8), `scripts/confirm.sh` usage in its header. Verify: `make check` passes
  after groups 1–3 (record real output in the handoff).
  Done 2026-12-24: `make check` → harness 25 rules 0 violations, spec-validate 8 passed 0 failed, `make check: all
  validations passed`, exit 0 (test-engineer run).
  docs: AGENTS.md, docs/standards/validation.md, CONTRIBUTING.md, docs/standards/new-product.md, README.md, TODO-next-day.md, docs/standards/agent-tooling.md, scripts/confirm.sh header

## 4. Makefile wiring (devops)

- [x] 4.1 `Makefile` `deploy` target: after the existing usage check and before `sh infra/deploy/deploy.sh`, add
  `@sh scripts/confirm.sh "$(ENV)"`. Update the help text to say that a terminal asks for the environment name and CI runs
  without a prompt. Verify: `env -u CI make deploy ENV=dev HOST=h SSH_USER=u ENV_FILE=/dev/null SECRETS_FILE=/dev/null KNOWN_HOSTS=/dev/null </dev/null; echo $?`
  prints the refusal; the recipe fails with `Error 1` and make exits non-zero (2); `CI=true make deploy ENV=dev …`
  (same dummy inputs) gets past the confirmation and fails later in `deploy.sh`. (`make -n` cannot prove this: it prints recipes without running them.)
- [x] 4.2 **No workflow change.** `.github/workflows/_deploy.yml` and `main.yml` / `release.yml` stay as they are: `make deploy`
  runs on a GitHub runner (no terminal, `CI=true` set by GitHub). Verify: `git diff --stat -- .github/` prints nothing;
  `grep -rn "make deploy" .github/workflows/` shows the same calls as before. Record in the handoff why no edit was needed.
- [x] 4.3 `infra/README.md`: "What `make deploy` does" gains step 0 (a terminal asks for the environment name; CI does not
  prompt); the "Run a deploy by hand" line says that the person types the environment name. Release and Rollback sections
  unchanged. Verify: `grep -n "scripts/confirm.sh\|type" infra/README.md` shows both places.
- [x] 4.4 devops documents its work: `infra/README.md` (4.3), `Makefile` help (4.1). Verify: `make check` passes (record output).
  docs: infra/README.md, Makefile help

## 5. Independent verification (test-engineer, new session)

- [x] 5.1 Scenario mapping: every scenario of `specs/agent-roles`, `specs/delivery` and `specs/repo-validation` mapped to a
  test, a command or a review step, in a table in the handoff. Scenarios with no automated check are marked "review".
  Verify: the table has one row per scenario (count the `#### Scenario` headers).
- [x] 5.2 Re-run the confirmation cases independently, in a pseudo-terminal where the case needs one: `script` with the
  answer piped in, for (a) to (c); no terminal for (d) and (e). Then through `make`: `make deploy ENV=prod` and
  `make deploy ENV=dev` without a terminal and without `CI` (refused, the fake `ssh` on `PATH` is never called), and with
  `CI=true` (reaches `deploy.sh`). Verify: quote the outputs and exit codes. If `script` is unavailable, report those cases as
  not verified, not as passed.
- [x] 5.3 Mutation check: save a copy of the Makefile, temporarily remove the `scripts/confirm.sh` call from `make deploy`, run
  the tests of 3.4 and 5.2, show that they fail, then restore the copy and show they pass. Verify: quote both runs;
  `cmp` of the restored Makefile against the saved copy reports no difference.
  Gap found: TestConfirm did not catch the mutation; test-engineer added TestMakeDeploy_ConfirmsBeforeAnySSH (fails when
  mutated, passes restored).
- [x] 5.4 Flakiness: `make harness-test` run twice in a row, both pass. Verify: quote both results.
- [x] 5.5 Tool-file check (the only control for committed tool files, design D3): `git ls-files | grep -E '^(\.opencode|\.claude|\.cursor|\.gemini|\.agents)/|^\.github/(agents|prompts|skills)/|^opencode\.json$|^CLAUDE(\.local)?\.md$|^\.github/copilot-instructions\.md$'`
  prints nothing. Verify: quote the output.
- [x] 5.6 e2e: not applicable. No user-facing flow changes; reason recorded here (per the `openspec/config.yaml` rule for tasks).
- [x] 5.7 test-engineer documents its work: the verification table, the pseudo-terminal method and the independence
  statement in its handoff.
  Handoff (test-engineer, independent: new session, 2026-12-24): 22-scenario table (agent-roles 14, delivery 5,
  repo-validation 3): 13 review-only, scenario 19 (future destructive target) untestable now; tests TestConfirm (5 cases)
  and TestMakeDeploy_ConfirmsBeforeAnySSH added (gap F2 of 5.3); pty method `script -qec` (util-linux 2.41.3), fake ssh on
  PATH; findings F1 (4.1 wording, fixed), F2 (wiring test, added), F3/F4 (architect, fixed). docs: none needed (test only).

## 6. Security review (security-reviewer, new session; triggered)

- [x] 6.1 Review the triggered surfaces: `scripts/confirm.sh` (no secret printed; no way to pass the prompt without a
  terminal other than `CI=true`, documented as the limit), the Makefile deploy path, `security.md` rows (design D6 wording
  matches the real controls), and that `.github/**` is unchanged (`git diff --stat -- .github/` empty). Verify: the report
  quotes the commands it ran and their output.
- [x] 6.2 Report verdict (`approve`, `changes requested` or `owner decision needed`), findings with file:line. Verify: the
  report is in the handoff with `independent: new session` stated.
  Verdict: changes requested (2 low, 2 info; independent: new session). F1: `make -i` / `MAKEFLAGS=i` skipped the
  confirmation; F2: security.md row 41 missed the pseudo-terminal bypass. I1, I2 info only.
  docs: none needed: review only, no files edited
- [x] 6.3 **Owner gate:** owner approves the security report and the two newly accepted risks (AGENTS §7). Not verifiable
  from the repository; record the approval in the change.
  Owner approved on 2026-12-24: the security report and the two accepted risks (security.md rows 40 and 41) with the F2
  wording. F1: owner chose to fix it (devops joins confirm.sh and deploy.sh into one recipe line; test-engineer adds a
  `-i` case). Both follow-ups must be done before 7.1.
- [x] 6.4 (devops) F1 fix: Makefile deploy recipe `confirm.sh && deploy.sh` on one line; `make -i` and `MAKEFLAGS=i` must
  not reach deploy.sh.
  Done 2026-12-24 (devops): Makefile:111 is now `@sh scripts/confirm.sh "$(ENV)" && sh infra/deploy/deploy.sh …`. With
  fake ssh/curl logging calls: `make -i` and `MAKEFLAGS=i` without CI → refused, deploy.sh not reached, 0 calls (make
  exits 0 by design of -i); `CI=true` → reaches deploy.sh; no CI → refused, exit 2. `make check` passed.
  docs: none needed: Makefile help and infra/README.md step 0 still accurate
- [x] 6.5 (test-engineer) Add `-i`/`MAKEFLAGS=i` cases to TestMakeDeploy_ConfirmsBeforeAnySSH; mutation: they fail on the
  two-line recipe.
  Done 2026-12-24 (test-engineer, independent: new session): `-i` and `MAKEFLAGS=i` cases added to
  TestMakeDeploy_ConfirmsBeforeAnySSH (assert no ssh call, no deploy.sh output, refusal shown). Mutation: recipe split in
  two → both new cases FAIL (deploy.sh ran, 5 ssh calls); restored (cmp identical) → all 5 cases PASS. `make check` passed.
- [x] 6.6 (architect) F2 wording in security.md row 41.
  Done 2026-12-24 (architect): security.md row 41 now says any process that sets `CI=true`, or runs it under a
  pseudo-terminal and types the name, passes it, including an agent. history.yaml changelog line added. `make harness` →
  25 rules, 0 violations.
  docs: docs/standards/security.md, docs/decisions/history.yaml

## 7. Review (reviewer, new session)

- [x] 7.1 Code and design pass against the delta specs and this proposal: the deletions are complete; no tool-specific file
  is committed (task 5.5 output); no tool name appears in the specs (`grep -n -i "opencode\|claude\|copilot" openspec/changes/agent-tool-neutral/specs/**`
  returns nothing); role definitions changed only on the lines listed in 2.x; ADR 0002 and ADR 0003 decision text identical
  to the approved drafts of 0.1 and 0.2. Verify: quoted commands and output.
  Reviewer finding 1 (ADR 0002 wording edited after approval): resolved by owner 2026-12-24, who confirmed the edit;
  recorded in `docs/decisions/history.yaml`.
- [x] 7.2 Docs pass (lane L: documentation does it in 8.1; the reviewer checks that each handoff carries the `docs:` field).
- [x] 7.3 Independence check: each verification handoff (5, 6, 7, 8) states `independent:`. Verify: quote the handoff lines.
- [x] 7.4 Verdict and report.
  Verdict: approve (re-review, reviewer independent: new session, 2026-12-24). First review: changes requested (findings
  1–4 resolved, 5 nit). `make check` exit 0.

## 8. Documentation (documentation, new session)

- [x] 8.1 Documentation report: table `required doc | status (ok/missing/wrong) | responsible role | fixed?` against the
  documentation map (`docs/agents/README.md`) for every changed area: decisions (architect), role docs and standards
  (architect; `validation.md` implementer), root docs (implementer), infra (devops), specs (planner). Verify: `make check`
  passes after any fix; every changed file maps to at least one row.
  Done 2026-12-24 (documentation): all rows ok except one `missing`: `docs/standards/validation.md` "Other checks" listed
  the `deploy.sh` tests but not the `confirm.sh` / `make deploy` tests (TestConfirm: implementer, 3.4;
  TestMakeDeploy_ConfirmsBeforeAnySSH: test-engineer, 5.3/6.5, whose handoff said "docs: none needed"). Fixed: one bullet
  added. `docs/standards/testing.md` needs no row: its table lists coverage-gated modules, and both tests run in
  `tools/harness` under `make harness-test` (same as the existing `deploy_test.go`). `make check` → harness 25 rules,
  0 violations; coverage 96.9 %; spec-validate 8 passed, 0 failed; `make check: all validations passed`, exit 0.
- [x] 8.2 Escalations (decision or rule changes) go to the architect through the orchestrator; none are edited here.
  None needed. Noted, no action: ADR 0003 line 12 context inaccuracy is already clarified in `history.yaml`; ADR 0003
  "Enforced by" and D-0003 stay planned until 9.1; `openspec/specs/agent-roles` and `repo-validation` still name adapters
  until the archive (9.4) applies the deltas.
- [x] 8.3 `independent: new session` stated in the handoff.
  HANDOFF documentation → orchestrator | change: agent-tool-neutral | done: 8.1–8.3 | docs: docs/standards/validation.md
  | evidence: `make check` exit 0 (above) | open: none | independent: new session

## 9. Final verification and archive

- [x] 9.1 (architect) Move D-0003 from `planned_enforced_by` to `enforced_by: [scripts/confirm.sh, Makefile]` in the registry,
  and update the "Enforced by" section of ADR 0003 to match (design D8). Verify: `make harness` passes (R-REG-004).
  Done 2026-12-24 (architect): D-0003 enforced_by [scripts/confirm.sh, Makefile]; ADR 0003 'Enforced by' updated; history.yaml line added. `make harness` → 25 rules, 0 violations.
- [x] 9.2 (planner) `make check` passes; record the real output here.
  Done 2026-12-24: exit 0. `harness: 25 rules checked, 0 violations`; harness coverage 96.9% (min 80%); lint `0 issues.`;
  spec validation `Totals: 8 passed, 0 failed (8 items)`; generated demo service coverage 100.0% (min 80%);
  `make check: all validations passed`.
- [x] 9.3 (planner) `make spec-validate` passes; record the real output here.
  Done 2026-12-24: exit 0. `Totals: 8 passed, 0 failed (8 items)` (6 specs + changes agent-tool-neutral, template-clean-start).
- [x] 9.4 (planner) `openspec archive agent-tool-neutral --yes`, then update the Purpose line of `openspec/specs/agent-roles/spec.md`:
  replace "Defines agent responsibilities and owner-approval gates for repository setup and developer tool installation." with
  a sentence that also covers tool-neutral roles and independent verification (a delta cannot change Purpose). `make check`
  and `make spec-validate` pass after the archive. No owner approval needed for archiving (AGENTS §7).
  Done 2026-12-24 (planner): archived and Purpose updated; post-archive `make check` / `make spec-validate` output is in the planner handoff.
- [x] 9.5 Owner only (not verifiable from the repository): nothing further; the decisions are recorded in `proposal.md`.
