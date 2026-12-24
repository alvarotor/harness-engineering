# Tasks

Lane L. Full flow in `docs/agents/README.md`. Groups run in order. Every verification says which command proves it, and
records the real output in the handoff. Verification roles (test-engineer, security-reviewer, reviewer, documentation) start
in a new session or are run by another person (`agent-tool-neutral` design D5); their handoff says which.

**Dependency:** `agent-tool-neutral` must be applied and archived before group 0 can pass. This change assumes its state:
ADR 0002 and 0003 accepted, registry D-0002, D-0003 and P-0003, the `agent-tool-neutral` deltas merged into the six specs
(48 requirements, see design D6), and the rule texts it writes in `ARCHITECTURE.md` §6, `AGENTS.md` §8,
`docs/standards/agent-tooling.md`, `docs/standards/security.md` and `infra/README.md`.

## 0. Preconditions and owner gate (orchestrator, planner)

- [x] 0.1 (planner) Confirm the dependency. Verify, with the output quoted:
  `openspec list` shows no `agent-tool-neutral`; `ls openspec/changes/archive | grep agent-tool-neutral` lists one folder;
  `grep -n "^- Status:" docs/adr/0002-agent-free-repository.md docs/adr/0003-deploy-confirmation.md` prints `accepted` for both;
  `grep -c "^### Requirement:" openspec/specs/*/spec.md` gives agent-roles 10, delivery 12, developer-bootstrap 6,
  project-memory 8, repo-validation 8, service-template 4; `grep -h "^### Requirement:" openspec/specs/*/spec.md` contains
  every name in `specs/*/spec.md` of this change (`REMOVED` headers). Stop if any differs.
  Done 2026-12-24 on `127ca59`: `openspec list` → only `template-clean-start 3/57 tasks`; archive → `2026-12-24-agent-tool-neutral`;
  `0002…md:3:- Status: accepted`, `0003…md:3:- Status: accepted`; counts agent-roles:10, delivery:12, developer-bootstrap:6,
  project-memory:8, repo-validation:8, service-template:4. The 48 sorted names of the specs and of this change's deltas are
  identical (`diff` empty), and per capability too. Stale citations for groups 1–4: none in requirement names; see the
  0.1 notes below.
- [x] 0.2 (planner) Baseline before any edit: `make check` passes on the tree after `agent-tool-neutral`. Record the real output.
  Done 2026-12-24 on `127ca59`, clean tree: `harness: 25 rules checked, 0 violations`; harness tests `coverage 96.9% (min 80%)`;
  lint `0 issues.`; spec-validate `Totals: 7 passed, 0 failed (7 items)` (six specs + `change/template-clean-start`);
  template-test demo service `coverage 100.0% (min 80%)`; `make check: all validations passed`, exit 0.

0.1 notes for the roles of groups 1–5 (checked on `127ca59`; tasks not rewritten):
- Cited line numbers all match today: `ARCHITECTURE.md` 99, 102, 176; `agent-tooling.md` 7; `security.md` 37, 40, 41;
  `infra/README.md` 138, 181, 187; `infra/AGENTS.md` 31; `docs/agents/devops.md` 10, 18, 41; `release.yml` 2; `AGENTS.md` 68,
  82, 83; `CONTRIBUTING.md` 55; `scripts/confirm.sh` 2, 4; `confirm_test.go` 1; `new-service.sh` 21; `docs.go` 22;
  `reviewer.md` `independent:` on 23 and 42; `R-AGENT-002`/`checkRoleAdapters` absent from `tools/harness`.
- Task 2.1 (architect): the sentence to keep word for word is wrapped today across `ARCHITECTURE.md` lines 103–104
  ("(IaC apply" / "and destroy, …"). The verify `grep -n "IaC apply and destroy, image promotion to prod"` prints one
  line only if the rewritten bullet keeps that phrase on one source line.
- Not covered by any task (task 5.5 will report it): `docs/standards/validation.md:41` "`scripts/confirm.sh` (ADR 0003)".
  Task 4.6 says `validation.md` is not changed. Needs an owner of the fix (implementer in group 4, same comment change as
  4.1 → "(`ARCHITECTURE.md` §6)") or a task update by the planner (the orchestrator routes, never edits). Closed by task 4.7.
- Expected task 5.5 hit, not a finding to fix in groups 1–4: `openspec/specs/delivery/spec.md:143` "(ADR 0001)"; specs change
  only through archive, and task 9.3 retires the file. The test-engineer classifies it as such.
- [x] 0.3 (architect) Review design D1 (decision change), D2 (fold map) and D3 (template-only protocol). Handoff with the
  verdict, or the requested changes. This is the architect review the proposal requires.
  Done 2026-12-24: 2 review rounds, all findings applied.
- [x] 0.4 (orchestrator) Present to the owner: `proposal.md`, `design.md` (D1 table and the open questions Q-1 to Q-5), the six
  delta specs, and the architect's verdict.
- [x] 0.5 **Owner gate:** owner approves the proposal, the deletion of the records (D1) and the one-time exception to the
  `AGENTS.md` §5 supersede and history steps (`AGENTS.md` §4 option c, design D1), and answers Q-1 to Q-5. Record the
  approval date and the answers in `proposal.md` "Owner approval". Not verifiable from the repository.
  Approved 2026-12-24, including the one-time exception (records deleted, not superseded; the pull request and git history
  are the record). Answers in `design.md` "Owner answers (2026-12-24)". Apply starts only after `agent-tool-neutral` is
  archived (task 0.1).

## 1. Template-only protocol (architect)

Marker convention (design D3): every template-only text is either one unwrapped source line whose text starts with
`**Template only:**`, or a section whose heading carries the marker (`## Template only: …`).

- [x] 1.1 `AGENTS.md` §3 and §5: add one `**Template only:**` line each (design D3). §3: the template keeps no records; a
  template change edits the rule text, with the process in `CONTRIBUTING.md` "Template only: Changing the template". §5: the
  line says that, in the template, it replaces the last sentence of §5 ("Changing a starting rule … records the new choice as
  a decision"): the rule text is edited directly, no decision is recorded, and the architect validates the edit in the change.
  The §5 sentence itself is not changed. Verify: `grep -n "Template only:" AGENTS.md` prints 2 lines;
  `grep -n "records the new choice as a decision" AGENTS.md` still prints 1 line.
- [x] 1.2 `CONTRIBUTING.md`: add the section `## Template only: Changing the template` with the eight steps of design D3
  (including `skip_specs: true` in steps 1 and 3, the one-line "Why:" / "Revisit when:" step, and where the architect's
  validation goes). After the "Changing a starting rule" paragraph, add one `**Template only:**` line saying that, in the
  template, the section above replaces that paragraph; the paragraph itself is not changed.
  Replace the paragraph "The template's starting rules live in … plus a few template decisions in the registry (from `D-0001`) …
  numbers its own decisions after them" with the product statement: a product starts with empty records and numbers its
  decisions from D-0001. Verify: `grep -n "D-0001\|ADR 0001" CONTRIBUTING.md` prints only the product statement line and the
  release row (line 55, fixed in task 2.8);
  `grep -c "Template only:" CONTRIBUTING.md` prints 2 (the replacing line and the section heading);
  `grep -n "skip_specs" CONTRIBUTING.md` prints the step lines.
- [x] 1.3 `openspec/config.yaml`: add one `**Template only:**` line to `context` (the template records a decision change in the rule
  text, not an ADR; template changes set `skip_specs: true`), and one to `rules.proposal` / `rules.design` where they name ADRs
  (a quoted YAML string, because an unquoted `*` starts a YAML alias; the marker starts the text after the list dash and the
  quote). Verify:
  `grep -n "Template only:" openspec/config.yaml` lists them; `openspec validate template-clean-start --strict` passes.
- [x] 1.4 `README.md`: one `**Template only:**` line after the first paragraph: the template keeps no decision records or
  specs; see `CONTRIBUTING.md` "Template only: Changing the template". Verify: `grep -n "Template only:" README.md` prints one line.
- [x] 1.5 `docs/standards/definition-of-done.md`: one `**Template only:**` line after the item "New or changed preferences and
  decisions are persisted" (no ADR or registry entry in the template; the rule text is edited) and one after "the OpenSpec change
  is archived by the planner" (the template deletes its change folder after archive, design D4). Verify: `grep -c "Template only:"`
  prints 2.
- [x] 1.6 `docs/agents/architect.md` (Responsibilities) and `docs/agents/planner.md` (Responsibilities, "archive"): one
  `**Template only:**` line each, pointing to `CONTRIBUTING.md` "Template only: Changing the template". Verify:
  `grep -ln "Template only:" docs/agents/*.md` lists exactly these two files.

## 2. Fold the records into rules (architect, devops, implementer)

- [x] 2.1 (architect) `ARCHITECTURE.md` §6: rewrite the release bullet (G7): the rule in full, "Why: no single person blocks a
  release", no ADR link; keep the accepted-risks pointer to `security.md`. Rewrite the confirmation bullet (G7, ATN task 2.8):
  keep the sentence "Future destructive or prod-affecting targets (IaC apply and destroy, image promotion to prod) confirm the
  same way." word for word; add "Not an approval step: no one signs off and no reviewer is added to `prod`; the release rule
  above is unchanged", the known limit "anything can set `CI=true`, or run the deploy under a pseudo-terminal and type the
  name (a person, a script or an agent), so it is an accident guard, not a security control" (the owner-accepted risk in
  `docs/standards/security.md` row 41), and "Revisit when: a deploy goes to the wrong environment because a script set `CI=true`, or the team
  needs a control that does not depend on an environment variable (for example a second person's approval); or the first
  infrastructure or promote target is added (Q6): its author follows this rule and records any different pattern as a
  decision." Drop "ADR 0003". `ARCHITECTURE.md` §11 row: "Prod releases on trust (ADR 0001)" → "Prod releases on trust".
  `ARCHITECTURE.md` §9 table: add row "HTTP timeouts" (G5, design D6 ST-02). Verify:
  `grep -n "ADR 00\|adr/00" ARCHITECTURE.md` prints nothing (today: lines 99, 102, 176);
  `grep -n "IaC apply and destroy, image promotion to prod" ARCHITECTURE.md` prints one line;
  `grep -c "pseudo-terminal" ARCHITECTURE.md` prints `1`; `make harness` passes (R-DOC-001).
- [x] 2.2 (architect) `docs/standards/agent-tooling.md`: line 7, drop "(ADR 0002)". After the ATN rewrite (ATN task 2.7), add the
  section "Why and revisit" (G3): the rationale of ADR 0002 in three lines, the accepted losses (per-role file and shell
  permissions, automatic delegation, per-role models; the tool "ask" guards are replaced by the confirmation in
  `ARCHITECTURE.md` §6), and the three revisit triggers. Check that the rule sentence "no tool-specific agent configuration
  committed; review checks it" is present; add it if not, with the example list of tool-specific paths (`.opencode/`,
  `opencode.json`, `.claude/`, `CLAUDE.md`, `.cursor/`, `.gemini/`, `.agents/`, `.github/agents/`, `.github/prompts/`,
  `.github/skills/`, `.github/copilot-instructions.md`) and the sentence "No harness rule and no ignore-file entry enforce it
  (rejected by the owner); review catches a committed tool file." Verify: `grep -n -i "adr\|adapter"
  docs/standards/agent-tooling.md` prints nothing; `grep -n "opencode" docs/standards/agent-tooling.md` prints only the example
  list line; `grep -n "ignore-file" docs/standards/agent-tooling.md` prints one line; `grep -n "Why and revisit"
  docs/standards/agent-tooling.md` prints one line.
- [x] 2.3 (architect) `docs/standards/security.md`: in the accepted-risk rows (lines 37, 40, 41), replace the ADR 0001 link
  (`../adr/0001-…md`) with "`ARCHITECTURE.md` §6"; in row 40 the inline Markdown link "(ADR 0002)" in the risk column becomes
  "(`docs/standards/agent-tooling.md`)"; in row 41 the inline Markdown link "(ADR 0003)" in the risk column becomes
  "(`ARCHITECTURE.md` §6)"; replace "Revisit trigger: ADR 0002" and "Revisit trigger: ADR 0003" with the "Revisit when" wording
  of design D2. The rest of each risk text, including row 41's pseudo-terminal clause, and all mitigation text stay word for
  word. Verify: `grep -n "ADR 00\|adr/00" docs/standards/security.md` prints nothing;
  `grep -c "pseudo-terminal" docs/standards/security.md` prints `1`; `make harness` passes (R-DOC-001);
  `git diff -- docs/standards/security.md` shows only the lines named here.
- [x] 2.4 (devops) `infra/README.md`: lines 181 and 187 (ADR 0001 links) → "`ARCHITECTURE.md` §6"; checklist item 2 and item 1 keep
  their settings. "What make deploy does" step 0 (line 138, G7): the ADR 0003 link → "`ARCHITECTURE.md` §6", and add: "With a
  terminal attached, the typed answer decides, whatever `CI` is set to. With no terminal and no `CI=true`, the deploy is
  refused. The check runs before any file is read and before the host is contacted." Checklist item 7 (G8): add "No CODEOWNERS
  file. Review between people is optional; the reviewer role is the code-quality gate before merge in lanes M and L, not a
  deploy gate." and a one-line "Why". "Deploy" section (G9): after step 4, state that the runner's copies of the SSH key,
  known-hosts file and env files are removed after the step, success or failure.
  Verify: `grep -n "adr/00\|ADR 00" infra/README.md` prints nothing; `grep -n "CODEOWNERS" infra/README.md` prints one line;
  `grep -n "before the host is contacted" infra/README.md` prints one line; `make harness` passes.
- [x] 2.5 (devops) `infra/AGENTS.md` (Delivery bullet, line 31) and `docs/agents/devops.md` (Responsibilities, line 10): the ADR 0001
  link → `ARCHITECTURE.md` §6. `docs/agents/devops.md` lines 18 and 41: plain text "(ADR 0003)" / ", ADR 0003" →
  "`ARCHITECTURE.md` §6". `.github/workflows/release.yml` line 2: `(docs/adr/0001-prod-release-by-developers.md)` →
  `(ARCHITECTURE.md §6)`. Comment only. Verify: `grep -rn "ADR 00\|adr/00" infra .github docs/agents` prints nothing;
  `git diff -- .github/workflows/release.yml` shows one changed line, a comment (design D7).
  Done 2026-12-24 (devops, tasks 2.4–2.5): every Verify passed. `infra/README.md` step 0 rules added ("before the host is
  contacted" on line 142), CODEOWNERS on line 200, ADR links → `ARCHITECTURE.md` §6;
  `grep -rn "ADR 00\|adr/00" infra .github docs/agents` → nothing; `release.yml` line 2 comment only (the orchestrator first
  wrongly forbade `.github`, then routed it to devops).
  docs: `infra/README.md`, `infra/AGENTS.md`, `docs/agents/devops.md`, `.github/workflows/release.yml` (comment).
- [x] 2.6 (architect) `docs/agents/reviewer.md`: Purpose gets the P-0002 sentence (G8: human review optional; the reviewer role is
  the code-quality gate, not a deploy gate). Process pass gets one item (G7, DL-12): a new target that applies or destroys
  infrastructure or data, or promotes an image to prod, and does not call `scripts/confirm.sh` → "changes requested". The
  orchestrator-edit and `independent:` findings are already in the Process pass (G2, closed by `agent-tool-neutral`); do not
  add them again. Verify: `grep -n "independent:" docs/agents/reviewer.md` prints 2 lines (Process pass and Handoff);
  `grep -n "not a deploy gate" docs/agents/reviewer.md` prints one line; `grep -n "scripts/confirm.sh" docs/agents/reviewer.md`
  prints one line.
- [x] 2.7 (architect) `AGENTS.md`: §7 line 68, the `D-0001` link to the release ADR → "(`ARCHITECTURE.md` §6)";
  §8 rows added by ATN (lines 82, 83: ADR 0002, ADR 0003 links) → `docs/standards/agent-tooling.md` and `ARCHITECTURE.md` §6; §9 (G1): add
  "The approval names the tool; running the diagnostic approves nothing. Commands that need `sudo` go to the owner." Verify:
  `grep -n "ADR 00\|adr/00\|D-000" AGENTS.md` prints nothing (the `Template only:` lines of task 1.1 name no ID; the §4
  placeholder `(ADR <NNNN>)` is not matched); `make harness` passes.
- [x] 2.8 (architect) `CONTRIBUTING.md`: Prerequisites gets the bootstrap and doctor behaviour sentence (G4): bootstrap identifies
  Termux before generic Linux and prints `pkg install make` without calling `pkg`; `make doctor` names each missing command and
  exits non-zero; neither installs anything. Release row (daily commands) → `ARCHITECTURE.md` §6 instead of ADR 0001. Change
  workflow step 6 (G8): the reviewer role is the gate; human review optional. Verify: `grep -n "adr/0\|ADR 000" CONTRIBUTING.md`
  prints nothing outside the "Changing the template" section; `grep -n "pkg install make"` shows the new sentence.
- [x] 2.9 (architect) `docs/standards/engineering.md` Repository conventions (G6): add one bullet for `make new-service`: the
  name rule `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`; refused names and existing folders change nothing; a name may not escape `services/`
  or `apps/`. Verify: `grep -n "new-service" docs/standards/engineering.md` shows the bullet.
- [x] 2.10 (architect) `docs/standards/new-product.md`: step 3 extended (Q-1), using the marker convention of design D3: find
  the markers with `grep -rn "Template only:" .`; delete every line whose text starts with `**Template only:**`, and delete
  every section whose heading carries the marker, from the heading to the line before the next heading of the same or a
  higher level (this removes `CONTRIBUTING.md` "Template only: Changing the template"). Step 8: the product's registry starts
  empty; its first decision is D-0001, its first preference P-0001; the template's Q1–Q8 stay as its questions. Verify:
  `grep -n "Template only:\|D-0001" docs/standards/new-product.md` shows both; `grep -n "heading" docs/standards/new-product.md`
  shows the section rule in step 3.
- [x] 2.11 (architect) `docs/adr/README.md`: the paragraph about template ADRs (from `0001`) is replaced by the template-only
  sentence of design D3. The status rules, the format and the index header stay. Index rows are removed in task 3.1. Verify:
  `grep -n "Template only:" docs/adr/README.md` prints one line.

## 3. Remove the records (architect)

- [x] 3.1 `git rm docs/adr/0001-prod-release-by-developers.md docs/adr/0002-agent-free-repository.md docs/adr/0003-deploy-confirmation.md`;
  `docs/adr/README.md` index: remove the three rows, keep the header row. Verify: `ls docs/adr` prints `README.md` only;
  `make harness` passes (R-REG-002, R-REG-003).
- [x] 3.2 `docs/decisions/registry.yaml`: `decisions: []` and `preferences: []`. Header rewritten (design D3: one
  `# **Template only:**` line, and the unmarked product numbering line). Keep the schema comments, `assumptions: []`,
  `open_questions` Q1–Q8 with their `needed_by` triggers, and `version: 1`. Verify: `grep -c "id: [DP]-" docs/decisions/registry.yaml`
  prints `0`; `make harness` passes (R-REG-001, R-REG-004, R-REG-005).
- [x] 3.3 `docs/decisions/history.yaml`: `decisions: []`, `preferences: []`, `resolved_questions: []`, `changelog: []`; header
  rewritten (one `# **Template only:**` line). This deletes P-0001, its `superseded_by: P-0002` and Q9 without a changelog line
  (one-time exception, design D1). Verify: `grep -c "id:\|status:" docs/decisions/history.yaml` prints `0`; `make harness` passes
  (R-REG-006).
- [x] 3.4 Confirm `docs/decisions/` still holds both files and `docs/adr/README.md` (R-STRUCT-001). Verify: `make harness` passes.
  Done 2026-12-24 (architect, groups 1, 2.1–2.3, 2.6–2.11, 3.1–3.4): every Verify passed, e.g. 1.1 two `Template only:` lines
  in `AGENTS.md`; 2.1 the IaC phrase on one line (106), `pseudo-terminal` count 1; 2.3 `security.md` changed only on lines
  37, 40, 41; 3.1 the three ADRs `git rm`'d; 3.2 `grep -c "id: [DP]-"` → `0`; 3.3 → `0`; 3.4 `make harness` 25 rules,
  0 violations. Final `make check` exit 0. Wording notes for the reviewer: the `AGENTS.md` §5 marker paraphrases the replaced
  sentence (so the 1.1 grep stays 1); `AGENTS.md` §9 keeps the old and the new `sudo` text; `ARCHITECTURE.md` §6 keeps
  "Approval, if any, is between people"; marker lines after list items render inside the item but are one source line.
  docs: `AGENTS.md`, `ARCHITECTURE.md`, `CONTRIBUTING.md`, `README.md`, `openspec/config.yaml`, `docs/adr/README.md` (+3 ADRs
  deleted), `docs/decisions/registry.yaml`, `docs/decisions/history.yaml`,
  `docs/standards/{agent-tooling,security,engineering,new-product,definition-of-done}.md`,
  `docs/agents/{architect,planner,reviewer}.md`.

## 4. Code and workflow comments (implementer)

- [x] 4.1 `scripts/confirm.sh` line 2 (ATN): "(ADR 0003)" → "(`ARCHITECTURE.md` §6)". Line 4 ("Limit: anything can set
  CI=true."): add ", or run this under a pseudo-terminal and type the name", matching `ARCHITECTURE.md` §6. Comments only, no
  behaviour change. Verify: `grep -n "ADR" scripts/confirm.sh` prints nothing; `grep -c "pseudo-terminal" scripts/confirm.sh`
  prints `1`; `make harness-test` passes.
- [x] 4.2 `tools/harness/internal/deploy/confirm_test.go` line 1 (ATN): the same comment change. Verify: `make harness-test` passes
  with coverage ≥ 80 %; `make harness-lint` passes.
- [x] 4.3 `scripts/new-service.sh` line 21: "Same rule as the spec" → "Same rule as `docs/standards/engineering.md`". No behaviour change.
  Verify: `make template-test` passes.
- [x] 4.4 `tools/harness/internal/check/docs.go` line 22: "(spec agent-roles)" → "(`docs/agents/README.md`)". No behaviour change. Verify: `make harness-test`
  passes.
- [x] 4.5 Harness rules: no change (design D5). Verify: `grep -rn "R-AGENT-002\|checkRoleAdapters" tools/harness` shows only what
  ATN left (if anything); `make harness` passes.
- [x] 4.6 Implementer documents its own work: `docs/standards/validation.md` is not changed (no rule added or removed); the handoff
  lists tasks 4.1–4.5 and the `make` outputs. Task 4.7 later changed `validation.md` (one citation, no rule).
- [x] 4.7 (orchestrator-routed, closes the 0.1 note) `docs/standards/validation.md:41`: "(ADR 0003)" → "(`ARCHITECTURE.md` §6)".
  Text only, no rule added or removed. Verify: `grep -n "ADR 00" docs/standards/validation.md` prints nothing.
  Task line added by the planner (orchestrator routed the work to the implementer).
  Done 2026-12-24 (implementer, tasks 4.1–4.7): comment and doc changes only; `make harness-test` coverage 96.9 %,
  `make harness-lint` 0 issues, `make template-test` coverage 100 %, uncached deploy and check tests ok.
  docs: `docs/standards/validation.md`; comments in `scripts/confirm.sh`, `scripts/new-service.sh`,
  `tools/harness/internal/check/docs.go`, `tools/harness/internal/deploy/confirm_test.go`.

## 5. Traceability check and a dry run of the product path (test-engineer, new session)

- [x] 5.1 Traceability: for each of the 48 rows of design D6, open the location named and confirm the behaviour is stated there
  (existing rows) or was added by groups 1–2 (G-rows). Report a table: ID | location | confirmed (yes/no) | note. Verify: 48 rows
  (`grep -c "^| [A-Z][A-Z]-[0-9][0-9] |" design.md` prints `48`).
- [x] 5.2 Zero-record check on the real tree after groups 1–4 (specs still present, so `make spec-validate` still validates the
  deltas): `make check` passes. Record the real output.
- [x] 5.3 Product path (dry run on a copy in a temporary folder, never in the repository): copy the tree, remove every
  `**Template only:**` line and section, add `docs/adr/0001-example.md` with `- Status: accepted` and a registry decision
  `D-0001` pointing to it, run `go -C tools/harness run ./cmd/harness check -root <copy>`. Expect 0 violations. Quote the output.
- [x] 5.4 Zero-record check on the same copy, with the six spec folders removed: `make harness` passes (0 violations) and
  `openspec validate --all --strict --no-interactive` exits 0. Quote the output. This repeats the measurement of design "Starting
  state" after the fold.
- [x] 5.5 Scope check: `grep -rn -E "D-000[0-9]|P-000[0-9]|Q9|ADR 000[0-9]|adr/000[0-9]" --exclude-dir=.git --exclude-dir=archive --exclude-dir=changes --exclude=check_test.go .`
  `tools/harness/internal/check/check_test.go` is excluded: its hits (`D-0001`, `D-0002`, `P-0001`–`P-0003`, `P-0009`,
  `docs/adr/0001-go.md`, `0002-ts.md`, `0003-x.md`) are harness test fixtures, not citations. Allowed hits, and only these:
  the product numbering lines that name the first IDs of a product ("D-0001", "P-0001") in `docs/standards/new-product.md`
  step 8, the `CONTRIBUTING.md` product statement (task 1.2) and the `docs/decisions/registry.yaml` header (task 3.2). The
  `(ADR <NNNN>)` placeholder in `AGENTS.md` §4 is product wording and is not matched. Any other hit is a finding. Quote the
  output and classify every hit.
- [x] 5.6 e2e: not applicable. No user-facing flow and no running service changes. Reason recorded here.
- [x] 5.7 Test-engineer documents its work: the traceability table, the dry-run outputs and the independence statement
  (`independent: new session`) in the handoff.
  Done 2026-12-24 (test-engineer, `independent: new session`):
  - 5.1: 48 D6 rows checked; 43 confirmed, 5 partial: DL-05, DL-08, DL-12, ST-03 missing wording; DL-03 and DL-10
    contradicted by old `infra/README.md` text. Findings F1–F6 below, all closed.
  - 5.2: `make check` exit 0 twice (the second with `GOFLAGS=-count=1`); deploy tests 7/7 PASS, none skipped.
  - 5.3: dry run on a `/tmp` copy: the script removed every template-only line and section; example ADR 0001 + `D-0001` →
    harness 0 violations once the ADR index row exists (R-REG-003 needs the row, as `AGENTS.md` §3 says). Product text reads
    correctly; only cosmetic double blank lines.
  - 5.4: six spec folders removed → harness 0 violations; `openspec validate --all --strict` passes; in the full product state
    it prints "No items found to validate".
  - 5.5: only the allowed hits (registry header, `new-product.md:30`, `CONTRIBUTING.md:88`) plus
    `openspec/specs/delivery/spec.md:143` (expected, removed by task 9.3). After F5 the registry header also names Q9: allowed
    (registry header).
  - 5.6: not applicable (reason above). 5.7 docs: none needed from the test-engineer.
  Findings and fixes:
  - F1 fixed (architect): `ARCHITECTURE.md` §6 adds "with an expected word that names the action and environment".
  - F2 fixed (architect: `ARCHITECTURE.md` §9 Secrets row; devops: `infra/README.md` Secrets): secret values must not be
    passed on the command line.
  - F3 (devops, `infra/README.md` ~160): documents what is true: the digest lookup runs in `_deploy.yml` before the secrets
    and key are written and before `make deploy` (the host is never contacted); a partial `release.env` on the runner is
    removed by the always-run cleanup. Owner decision 2026-12-24: document what is true; the spec's stronger "fails before it
    writes the release env file" is dropped with the specs (task 9.3); no workflow change.
  - F4 fixed (devops): `infra/README.md` ~132 "after owner approval" → the tag push is the release approval; the residual-risk
    text (~294) no longer claims reviewers on `prod` (only `v*.*.*` tags; no required reviewers).
  - F5 fixed (architect): registry header: a product continues its questions at Q9.
  - F6: not an issue (groups 1–4 were ticked; the test-engineer read the file before the planner's update).
  - Handoff for F2/F3/F4 (devops, 2026-12-24): `infra/README.md` Secrets (no secrets on the command line), digest-lookup
    wording per `_deploy.yml`, line ~132 tag push is the approval, residual risk no reviewers on prod. `make harness`
    0 violations. docs: `infra/README.md`.

## 6. Security review (security-reviewer, new session; triggered, design D7)

- [x] 6.1 Check with `git diff` that the diff touches only links, comments and revisit wording: `docs/standards/security.md` (the
  accepted-risk rows: no mitigation text changed), `scripts/confirm.sh` and `tools/harness/internal/deploy/confirm_test.go`
  (comments), `.github/workflows/release.yml` (one comment line; no `permissions:`, trigger, step, `uses:` or secret change).
  Verify: quote the `git diff --stat` and the changed lines.
- [x] 6.2 Confirm that no accepted risk is added, removed or weakened, and that the "Security review triggers" table is unchanged.
  Verify: `git diff -- docs/standards/security.md | grep "^[-+]" ` quoted.
- [x] 6.3 Verdict (`approve`, `changes requested` or `owner decision needed`), findings with file:line, and `independent:` stated.
  Done 2026-12-24 (security-reviewer, `independent: new session`, tasks 6.1–6.3): verdict **approve**.
  - Diff scope: `docs/standards/security.md` only links and revisit wording in rows 37, 40, 41 (risk and mitigation text
    identical); `scripts/confirm.sh`, `confirm_test.go`, `scripts/new-service.sh`, `docs.go` comment-only;
    `.github/workflows/release.yml` line 2 comment only. "Security review triggers" table unchanged.
  - Extra scope checked against code: F2 (secrets never on the command line), F3 (digest lookup wording true per
    `_deploy.yml` 79–146), F4 (the tag push is the approval; the false "reviewers on prod" removed). All four starting rules
    have homes.
  - Findings: 1 low: `infra/README.md` ~294 should link the `security.md` accepted-risk rows (owner chose to fix; devops).
    2 info: `ARCHITECTURE.md` §9 Secrets "env vars" vs `_FILE` (pre-existing); §6 "expected word" applies to future
    targets only.
  - `make check` exit 0; `make secrets-scan` 25 commits, no leaks; `gitleaks --no-git` on the tree, no leaks.
    Docs: none (review only).
- [x] 6.4 **Owner gate:** owner approves the report (AGENTS §7). Not verifiable from the repository.
  Owner approved the security report on 2026-12-24. No newly accepted risk. Low finding: fix the link (devops).
  Handoff for the low finding (devops, 2026-12-24): `infra/README.md` ~297 links
  `security.md#known-accepted-risks-template-defaults`; `make harness` 0 violations. docs: `infra/README.md`.

## 7. Review (reviewer, new session)

- [x] 7.1 The change matches its proposal and design: the records are deleted as the one-time exception of D1 (owner-confirmed
  at gate 0.5); the fold map (D2) is complete (every row has its destination); the gaps G1–G9 are closed; no ID remains in the
  rule files that the design does not name; the spec deltas name the 48 requirements
  exactly (task 0.1). Verify: quoted commands and output.
- [x] 7.2 Independence: the handoffs of groups 5, 6, 7 and 8 state `independent:` (group 9 is the planner). Verify: quote the
  lines.
- [x] 7.3 Verdict and report. Lane L: documentation (group 8) follows.
  Done 2026-12-24 (reviewer, `independent: new session`, tasks 7.1–7.3): verdict **approve**, with minor findings.
  - D1: the records are deleted. D2: the fold map is complete; nothing weakened. G1–G9 present. The 48 deltas match.
    Markers are correct; the product spot check is ok. `make check` exit 0.
  - Minor findings 1–4 fixed: 1 `AGENTS.md` §9 duplicate `sudo` text (architect); 2 task 7.2/7.3 group numbers (planner);
    3 task-update wording in the 0.1 note and the 4.7 origin line (planner); 4 devops handoff lines with `docs:` under the
    5.7 findings and 6.4 (planner).

## 8. Documentation (documentation, new session)

- [x] 8.1 Documentation report: `required doc | status (ok/missing/wrong) | responsible role | fixed?` for each changed area: decisions
  (architect: `docs/adr`, `docs/decisions`), the rule files (architect: `ARCHITECTURE.md`, `docs/standards`, `AGENTS.md`,
  `docs/agents`, `CONTRIBUTING.md`, `README.md`), infra (devops: `infra/README.md`, `infra/AGENTS.md`), code comments (implementer),
  specs (planner). Verify: `make check` passes after any fix; every changed file maps to at least one row.
- [x] 8.2 Escalations (decision or rule changes) go to the architect through the orchestrator; none are edited here.
- [x] 8.3 `independent: new session` stated in the handoff.
  Done 2026-12-24 (documentation, `independent: new session`): every changed doc ok (29 files), no fixes needed; references
  to removed records: only the allowed product-numbering lines + `openspec/specs/delivery/spec.md:143` (removed in 9.3);
  change-workflow docs consistent. 8.2: two optional Template-only pointers (`CONTRIBUTING.md` change workflow steps 2/7,
  `docs/agents/README.md` decision row): orchestrator decision: not added, already covered by `AGENTS.md` §3 and the
  `CONTRIBUTING.md` template section. `make check` exit 0. docs: none needed.

## 9. Final checks, retire the specs, delete the archive (planner)

- [x] 9.1 Prerequisites before archive: groups 1–8 done, owner gates 0.5 and 6.4 approved, reviewer verdict `approve`.
- [x] 9.2 Set the retirement in the change: add `retire_capabilities: true` to `openspec/changes/template-clean-start/.openspec.yaml`
  (keep `schema: spec-driven`). Verify: `openspec validate template-clean-start --strict --no-interactive` passes.
  Done 2026-12-24 (planner): 9.1 prerequisites met (groups 1–8 ticked; 0.5 and 6.4 approved; reviewer 7.3 `approve`).
  9.2: `Change 'template-clean-start' is valid`, exit 0. Outputs of 9.3–9.6 are in the planner handoff (this file is
  deleted with the archive in 9.4).
- [ ] 9.3 `openspec archive template-clean-start --yes`. It retires the six spec files (design D4). Verify: `find openspec/specs -name spec.md`
  prints nothing; `openspec list --specs` prints `No specs found`.
- [ ] 9.4 `git rm -r openspec/changes/archive` (removes every archived change, including `agent-tool-neutral` and this change).
  Verify: `ls openspec/changes` prints nothing, or only an empty folder; `openspec list` prints `No active changes found`.
- [ ] 9.5 Final `make check` and `make spec-validate` on the final tree. Record the real output. Expected: `harness` 0 violations,
  `spec-validate` "No items found to validate" exit 0.
- [ ] 9.6 Final scope grep (task 5.5) on the final tree. Record the output.
- [ ] 9.7 Planner documents its work: the retirement output, the archive output and the final `make check` output in the handoff.

## 10. Owner gate for the merge (not verifiable from the repository)

- [ ] 10.1 **Owner gate:** owner approves the merge of the pull request. The tag `vX.Y.Z` is not part of this change (AGENTS §7).
