# Tasks

Lane L. Full flow in `docs/agents/README.md`. Groups run in order. Every verification says which command proves it, and
records the real output in the handoff. Verification roles (test-engineer, security-reviewer, reviewer, documentation) start
in a new session or are run by another person (`agent-tool-neutral` design D5); their handoff says which.

**Dependency:** `agent-tool-neutral` must be applied and archived before group 0 can pass. This change assumes its state:
ADR 0002 and 0003 accepted, registry D-0002, D-0003 and P-0003, the `agent-tool-neutral` deltas merged into the six specs
(48 requirements, see design D6), and the rule texts it writes in `ARCHITECTURE.md` §6, `AGENTS.md` §8,
`docs/standards/agent-tooling.md`, `docs/standards/security.md` and `infra/README.md`.

## 0. Preconditions and owner gate (orchestrator, planner)

- [ ] 0.1 (planner) Confirm the dependency. Verify, with the output quoted:
  `openspec list` shows no `agent-tool-neutral`; `ls openspec/changes/archive | grep agent-tool-neutral` lists one folder;
  `grep -n "^- Status:" docs/adr/0002-agent-free-repository.md docs/adr/0003-deploy-confirmation.md` prints `accepted` for both;
  `grep -c "^### Requirement:" openspec/specs/*/spec.md` gives agent-roles 10, delivery 12, developer-bootstrap 6,
  project-memory 8, repo-validation 8, service-template 4; `grep -h "^### Requirement:" openspec/specs/*/spec.md` contains
  every name in `specs/*/spec.md` of this change (`REMOVED` headers). Stop if any differs.
- [ ] 0.2 (planner) Baseline before any edit: `make check` passes on the tree after `agent-tool-neutral`. Record the real output.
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

- [ ] 1.1 `AGENTS.md` §3 and §5: add one `**Template only:**` line each (design D3). §3: the template keeps no records; a
  template change edits the rule text, with the process in `CONTRIBUTING.md` "Template only: Changing the template". §5: the
  line says that, in the template, it replaces the last sentence of §5 ("Changing a starting rule … records the new choice as
  a decision"): the rule text is edited directly, no decision is recorded, and the architect validates the edit in the change.
  The §5 sentence itself is not changed. Verify: `grep -n "Template only:" AGENTS.md` prints 2 lines;
  `grep -n "records the new choice as a decision" AGENTS.md` still prints 1 line.
- [ ] 1.2 `CONTRIBUTING.md`: add the section `## Template only: Changing the template` with the eight steps of design D3
  (including `skip_specs: true` in steps 1 and 3, the one-line "Why:" / "Revisit when:" step, and where the architect's
  validation goes). After the "Changing a starting rule" paragraph, add one `**Template only:**` line saying that, in the
  template, the section above replaces that paragraph; the paragraph itself is not changed.
  Replace the paragraph "The template's starting rules live in … plus a few template decisions in the registry (from `D-0001`) …
  numbers its own decisions after them" with the product statement: a product starts with empty records and numbers its
  decisions from D-0001. Verify: `grep -n "D-0001\|ADR 0001" CONTRIBUTING.md` prints only the product statement line and the
  release row (line 55, fixed in task 2.8);
  `grep -c "Template only:" CONTRIBUTING.md` prints 2 (the replacing line and the section heading);
  `grep -n "skip_specs" CONTRIBUTING.md` prints the step lines.
- [ ] 1.3 `openspec/config.yaml`: add one `**Template only:**` line to `context` (the template records a decision change in the rule
  text, not an ADR; template changes set `skip_specs: true`), and one to `rules.proposal` / `rules.design` where they name ADRs
  (a quoted YAML string, because an unquoted `*` starts a YAML alias; the marker starts the text after the list dash and the
  quote). Verify:
  `grep -n "Template only:" openspec/config.yaml` lists them; `openspec validate template-clean-start --strict` passes.
- [ ] 1.4 `README.md`: one `**Template only:**` line after the first paragraph: the template keeps no decision records or
  specs; see `CONTRIBUTING.md` "Template only: Changing the template". Verify: `grep -n "Template only:" README.md` prints one line.
- [ ] 1.5 `docs/standards/definition-of-done.md`: one `**Template only:**` line after the item "New or changed preferences and
  decisions are persisted" (no ADR or registry entry in the template; the rule text is edited) and one after "the OpenSpec change
  is archived by the planner" (the template deletes its change folder after archive, design D4). Verify: `grep -c "Template only:"`
  prints 2.
- [ ] 1.6 `docs/agents/architect.md` (Responsibilities) and `docs/agents/planner.md` (Responsibilities, "archive"): one
  `**Template only:**` line each, pointing to `CONTRIBUTING.md` "Template only: Changing the template". Verify:
  `grep -ln "Template only:" docs/agents/*.md` lists exactly these two files.

## 2. Fold the records into rules (architect, devops, implementer)

- [ ] 2.1 (architect) `ARCHITECTURE.md` §6: rewrite the release bullet (G7): the rule in full, "Why: no single person blocks a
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
- [ ] 2.2 (architect) `docs/standards/agent-tooling.md`: line 7, drop "(ADR 0002)". After the ATN rewrite (ATN task 2.7), add the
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
- [ ] 2.3 (architect) `docs/standards/security.md`: in the accepted-risk rows (lines 37, 40, 41), replace the ADR 0001 link
  (`../adr/0001-…md`) with "`ARCHITECTURE.md` §6"; in row 40 the inline Markdown link "(ADR 0002)" in the risk column becomes
  "(`docs/standards/agent-tooling.md`)"; in row 41 the inline Markdown link "(ADR 0003)" in the risk column becomes
  "(`ARCHITECTURE.md` §6)"; replace "Revisit trigger: ADR 0002" and "Revisit trigger: ADR 0003" with the "Revisit when" wording
  of design D2. The rest of each risk text, including row 41's pseudo-terminal clause, and all mitigation text stay word for
  word. Verify: `grep -n "ADR 00\|adr/00" docs/standards/security.md` prints nothing;
  `grep -c "pseudo-terminal" docs/standards/security.md` prints `1`; `make harness` passes (R-DOC-001);
  `git diff -- docs/standards/security.md` shows only the lines named here.
- [ ] 2.4 (devops) `infra/README.md`: lines 181 and 187 (ADR 0001 links) → "`ARCHITECTURE.md` §6"; checklist item 2 and item 1 keep
  their settings. "What make deploy does" step 0 (line 138, G7): the ADR 0003 link → "`ARCHITECTURE.md` §6", and add: "With a
  terminal attached, the typed answer decides, whatever `CI` is set to. With no terminal and no `CI=true`, the deploy is
  refused. The check runs before any file is read and before the host is contacted." Checklist item 7 (G8): add "No CODEOWNERS
  file. Review between people is optional; the reviewer role is the code-quality gate before merge in lanes M and L, not a
  deploy gate." and a one-line "Why". "Deploy" section (G9): after step 4, state that the runner's copies of the SSH key,
  known-hosts file and env files are removed after the step, success or failure.
  Verify: `grep -n "adr/00\|ADR 00" infra/README.md` prints nothing; `grep -n "CODEOWNERS" infra/README.md` prints one line;
  `grep -n "before the host is contacted" infra/README.md` prints one line; `make harness` passes.
- [ ] 2.5 (devops) `infra/AGENTS.md` (Delivery bullet, line 31) and `docs/agents/devops.md` (Responsibilities, line 10): the ADR 0001
  link → `ARCHITECTURE.md` §6. `docs/agents/devops.md` lines 18 and 41: plain text "(ADR 0003)" / ", ADR 0003" →
  "`ARCHITECTURE.md` §6". `.github/workflows/release.yml` line 2: `(docs/adr/0001-prod-release-by-developers.md)` →
  `(ARCHITECTURE.md §6)`. Comment only. Verify: `grep -rn "ADR 00\|adr/00" infra .github docs/agents` prints nothing;
  `git diff -- .github/workflows/release.yml` shows one changed line, a comment (design D7).
- [ ] 2.6 (architect) `docs/agents/reviewer.md`: Purpose gets the P-0002 sentence (G8: human review optional; the reviewer role is
  the code-quality gate, not a deploy gate). Process pass gets one item (G7, DL-12): a new target that applies or destroys
  infrastructure or data, or promotes an image to prod, and does not call `scripts/confirm.sh` → "changes requested". The
  orchestrator-edit and `independent:` findings are already in the Process pass (G2, closed by `agent-tool-neutral`); do not
  add them again. Verify: `grep -n "independent:" docs/agents/reviewer.md` prints 2 lines (Process pass and Handoff);
  `grep -n "not a deploy gate" docs/agents/reviewer.md` prints one line; `grep -n "scripts/confirm.sh" docs/agents/reviewer.md`
  prints one line.
- [ ] 2.7 (architect) `AGENTS.md`: §7 line 68, the `D-0001` link to the release ADR → "(`ARCHITECTURE.md` §6)";
  §8 rows added by ATN (lines 82, 83: ADR 0002, ADR 0003 links) → `docs/standards/agent-tooling.md` and `ARCHITECTURE.md` §6; §9 (G1): add
  "The approval names the tool; running the diagnostic approves nothing. Commands that need `sudo` go to the owner." Verify:
  `grep -n "ADR 00\|adr/00\|D-000" AGENTS.md` prints nothing (the `Template only:` lines of task 1.1 name no ID; the §4
  placeholder `(ADR <NNNN>)` is not matched); `make harness` passes.
- [ ] 2.8 (architect) `CONTRIBUTING.md`: Prerequisites gets the bootstrap and doctor behaviour sentence (G4): bootstrap identifies
  Termux before generic Linux and prints `pkg install make` without calling `pkg`; `make doctor` names each missing command and
  exits non-zero; neither installs anything. Release row (daily commands) → `ARCHITECTURE.md` §6 instead of ADR 0001. Change
  workflow step 6 (G8): the reviewer role is the gate; human review optional. Verify: `grep -n "adr/0\|ADR 000" CONTRIBUTING.md`
  prints nothing outside the "Changing the template" section; `grep -n "pkg install make"` shows the new sentence.
- [ ] 2.9 (architect) `docs/standards/engineering.md` Repository conventions (G6): add one bullet for `make new-service`: the
  name rule `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`; refused names and existing folders change nothing; a name may not escape `services/`
  or `apps/`. Verify: `grep -n "new-service" docs/standards/engineering.md` shows the bullet.
- [ ] 2.10 (architect) `docs/standards/new-product.md`: step 3 extended (Q-1), using the marker convention of design D3: find
  the markers with `grep -rn "Template only:" .`; delete every line whose text starts with `**Template only:**`, and delete
  every section whose heading carries the marker, from the heading to the line before the next heading of the same or a
  higher level (this removes `CONTRIBUTING.md` "Template only: Changing the template"). Step 8: the product's registry starts
  empty; its first decision is D-0001, its first preference P-0001; the template's Q1–Q8 stay as its questions. Verify:
  `grep -n "Template only:\|D-0001" docs/standards/new-product.md` shows both; `grep -n "heading" docs/standards/new-product.md`
  shows the section rule in step 3.
- [ ] 2.11 (architect) `docs/adr/README.md`: the paragraph about template ADRs (from `0001`) is replaced by the template-only
  sentence of design D3. The status rules, the format and the index header stay. Index rows are removed in task 3.1. Verify:
  `grep -n "Template only:" docs/adr/README.md` prints one line.

## 3. Remove the records (architect)

- [ ] 3.1 `git rm docs/adr/0001-prod-release-by-developers.md docs/adr/0002-agent-free-repository.md docs/adr/0003-deploy-confirmation.md`;
  `docs/adr/README.md` index: remove the three rows, keep the header row. Verify: `ls docs/adr` prints `README.md` only;
  `make harness` passes (R-REG-002, R-REG-003).
- [ ] 3.2 `docs/decisions/registry.yaml`: `decisions: []` and `preferences: []`. Header rewritten (design D3: one
  `# **Template only:**` line, and the unmarked product numbering line). Keep the schema comments, `assumptions: []`,
  `open_questions` Q1–Q8 with their `needed_by` triggers, and `version: 1`. Verify: `grep -c "id: [DP]-" docs/decisions/registry.yaml`
  prints `0`; `make harness` passes (R-REG-001, R-REG-004, R-REG-005).
- [ ] 3.3 `docs/decisions/history.yaml`: `decisions: []`, `preferences: []`, `resolved_questions: []`, `changelog: []`; header
  rewritten (one `# **Template only:**` line). This deletes P-0001, its `superseded_by: P-0002` and Q9 without a changelog line
  (one-time exception, design D1). Verify: `grep -c "id:\|status:" docs/decisions/history.yaml` prints `0`; `make harness` passes
  (R-REG-006).
- [ ] 3.4 Confirm `docs/decisions/` still holds both files and `docs/adr/README.md` (R-STRUCT-001). Verify: `make harness` passes.

## 4. Code and workflow comments (implementer)

- [ ] 4.1 `scripts/confirm.sh` line 2 (ATN): "(ADR 0003)" → "(`ARCHITECTURE.md` §6)". Line 4 ("Limit: anything can set
  CI=true."): add ", or run this under a pseudo-terminal and type the name", matching `ARCHITECTURE.md` §6. Comments only, no
  behaviour change. Verify: `grep -n "ADR" scripts/confirm.sh` prints nothing; `grep -c "pseudo-terminal" scripts/confirm.sh`
  prints `1`; `make harness-test` passes.
- [ ] 4.2 `tools/harness/internal/deploy/confirm_test.go` line 1 (ATN): the same comment change. Verify: `make harness-test` passes
  with coverage ≥ 80 %; `make harness-lint` passes.
- [ ] 4.3 `scripts/new-service.sh` line 21: "Same rule as the spec" → "Same rule as `docs/standards/engineering.md`". No behaviour change.
  Verify: `make template-test` passes.
- [ ] 4.4 `tools/harness/internal/check/docs.go` line 22: "(spec agent-roles)" → "(`docs/agents/README.md`)". No behaviour change. Verify: `make harness-test`
  passes.
- [ ] 4.5 Harness rules: no change (design D5). Verify: `grep -rn "R-AGENT-002\|checkRoleAdapters" tools/harness` shows only what
  ATN left (if anything); `make harness` passes.
- [ ] 4.6 Implementer documents its own work: `docs/standards/validation.md` is not changed (no rule added or removed); the handoff
  lists tasks 4.1–4.5 and the `make` outputs.

## 5. Traceability check and a dry run of the product path (test-engineer, new session)

- [ ] 5.1 Traceability: for each of the 48 rows of design D6, open the location named and confirm the behaviour is stated there
  (existing rows) or was added by groups 1–2 (G-rows). Report a table: ID | location | confirmed (yes/no) | note. Verify: 48 rows
  (`grep -c "^| [A-Z][A-Z]-[0-9][0-9] |" design.md` prints `48`).
- [ ] 5.2 Zero-record check on the real tree after groups 1–4 (specs still present, so `make spec-validate` still validates the
  deltas): `make check` passes. Record the real output.
- [ ] 5.3 Product path (dry run on a copy in a temporary folder, never in the repository): copy the tree, remove every
  `**Template only:**` line and section, add `docs/adr/0001-example.md` with `- Status: accepted` and a registry decision
  `D-0001` pointing to it, run `go -C tools/harness run ./cmd/harness check -root <copy>`. Expect 0 violations. Quote the output.
- [ ] 5.4 Zero-record check on the same copy, with the six spec folders removed: `make harness` passes (0 violations) and
  `openspec validate --all --strict --no-interactive` exits 0. Quote the output. This repeats the measurement of design "Starting
  state" after the fold.
- [ ] 5.5 Scope check: `grep -rn -E "D-000[0-9]|P-000[0-9]|Q9|ADR 000[0-9]|adr/000[0-9]" --exclude-dir=.git --exclude-dir=archive --exclude-dir=changes --exclude=check_test.go .`
  `tools/harness/internal/check/check_test.go` is excluded: its hits (`D-0001`, `D-0002`, `P-0001`–`P-0003`, `P-0009`,
  `docs/adr/0001-go.md`, `0002-ts.md`, `0003-x.md`) are harness test fixtures, not citations. Allowed hits, and only these:
  the product numbering lines that name the first IDs of a product ("D-0001", "P-0001") in `docs/standards/new-product.md`
  step 8, the `CONTRIBUTING.md` product statement (task 1.2) and the `docs/decisions/registry.yaml` header (task 3.2). The
  `(ADR <NNNN>)` placeholder in `AGENTS.md` §4 is product wording and is not matched. Any other hit is a finding. Quote the
  output and classify every hit.
- [ ] 5.6 e2e: not applicable. No user-facing flow and no running service changes. Reason recorded here.
- [ ] 5.7 Test-engineer documents its work: the traceability table, the dry-run outputs and the independence statement
  (`independent: new session`) in the handoff.

## 6. Security review (security-reviewer, new session; triggered, design D7)

- [ ] 6.1 Check with `git diff` that the diff touches only links, comments and revisit wording: `docs/standards/security.md` (the
  accepted-risk rows: no mitigation text changed), `scripts/confirm.sh` and `tools/harness/internal/deploy/confirm_test.go`
  (comments), `.github/workflows/release.yml` (one comment line; no `permissions:`, trigger, step, `uses:` or secret change).
  Verify: quote the `git diff --stat` and the changed lines.
- [ ] 6.2 Confirm that no accepted risk is added, removed or weakened, and that the "Security review triggers" table is unchanged.
  Verify: `git diff -- docs/standards/security.md | grep "^[-+]" ` quoted.
- [ ] 6.3 Verdict (`approve`, `changes requested` or `owner decision needed`), findings with file:line, and `independent:` stated.
- [ ] 6.4 **Owner gate:** owner approves the report (AGENTS §7). Not verifiable from the repository.

## 7. Review (reviewer, new session)

- [ ] 7.1 The change matches its proposal and design: the records are deleted as the one-time exception of D1 (owner-confirmed
  at gate 0.5); the fold map (D2) is complete (every row has its destination); the gaps G1–G9 are closed; no ID remains in the
  rule files that the design does not name; the spec deltas name the 48 requirements
  exactly (task 0.1). Verify: quoted commands and output.
- [ ] 7.2 Independence: the handoffs of tasks 5, 6, 8 and 9 state `independent:`. Verify: quote the lines.
- [ ] 7.3 Verdict and report. Lane L: documentation (group 9) follows.

## 8. Documentation (documentation, new session)

- [ ] 8.1 Documentation report: `required doc | status (ok/missing/wrong) | responsible role | fixed?` for each changed area: decisions
  (architect: `docs/adr`, `docs/decisions`), the rule files (architect: `ARCHITECTURE.md`, `docs/standards`, `AGENTS.md`,
  `docs/agents`, `CONTRIBUTING.md`, `README.md`), infra (devops: `infra/README.md`, `infra/AGENTS.md`), code comments (implementer),
  specs (planner). Verify: `make check` passes after any fix; every changed file maps to at least one row.
- [ ] 8.2 Escalations (decision or rule changes) go to the architect through the orchestrator; none are edited here.
- [ ] 8.3 `independent: new session` stated in the handoff.

## 9. Final checks, retire the specs, delete the archive (planner)

- [ ] 9.1 Prerequisites before archive: groups 1–8 done, owner gates 0.5 and 6.4 approved, reviewer verdict `approve`.
- [ ] 9.2 Set the retirement in the change: add `retire_capabilities: true` to `openspec/changes/template-clean-start/.openspec.yaml`
  (keep `schema: spec-driven`). Verify: `openspec validate template-clean-start --strict --no-interactive` passes.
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
