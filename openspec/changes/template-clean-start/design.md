# Design

Records the design behind `proposal.md`. Lane L: every artifact is used. Starting rules are written in full here only where a
task needs the text; the files themselves are the source.

## Starting state (assumed, after `agent-tool-neutral` is applied and archived)

- Records present: `docs/adr/0001…0003` (0002 and 0003 from `agent-tool-neutral`), registry decisions D-0001, D-0002,
  D-0003, preferences P-0002, P-0003, open questions Q1–Q8 (kept), history with P-0001 (superseded), Q9 (resolved), changelog.
- Specs present: six capabilities in `openspec/specs/` (48 requirements after `agent-tool-neutral` is merged in, see
  D6), `openspec/specs/.gitkeep`. Archived changes in `openspec/changes/archive/`.
- Tree state before this change (measured 2026-12-24): `make harness` passes with 0 violations on the current tree.

**Evidence for the zero-record state (measured on a copy, not in the repository):** a copy with the three ADR files, the
decision and preference entries, the history content and all six spec files removed gives `harness: 25 rules checked,
16 violations`. All 16 are `R-DOC-001` broken links, in `AGENTS.md`, `ARCHITECTURE.md`, `CONTRIBUTING.md`,
`docs/adr/README.md`, `docs/agents/devops.md`, `docs/standards/security.md`, `infra/AGENTS.md` and `infra/README.md`. No other
rule fails. `openspec validate --all --strict` on the same copy: `No items found to validate`, exit 0; `openspec list --specs`:
`No specs found`, exit 0.

## D1. Decision change: a one-time, owner-confirmed exception (architect review, task 0.3)

This change removes accepted records. It does **not** follow the `AGENTS.md` §5 steps for changing an accepted decision
(new ADR with `Supersedes`, old ADR and registry entry set to `superseded` and moved to `history.yaml`, a changelog line).
It is a **one-time exception** to those steps: `AGENTS.md` §4 option (c), raised under §2 because the owner's request
contradicts §5. The owner confirms the exception at gate 0.5 (task 0.5); until then nothing is removed.

The records are **deleted, not superseded**:

- No ADR is set to `superseded`, no registry entry gets `superseded_by` or moves to `history.yaml`, no changelog line is
  written. The ADR files and the registry entries are removed.
- `history.yaml` is emptied. This also drops the recorded supersede chain **P-0001 → P-0002** (and the Q9 resolution);
  after this change the tree no longer shows that P-0002 replaced P-0001. The chain stays in git history only.
- The rules themselves are kept as rule text without IDs (D2). Only the records go.

After this change the exception is not needed again: template changes follow the template-only rule of D3, which in the
template replaces the last sentence of `AGENTS.md` §5. Products keep §5 unchanged.

What happens to each record:

| Record | Kind | After this change | Where its rule lives |
|---|---|---|---|
| ADR 0001 / D-0001 | accepted decision: prod releases on trust | file and entry deleted | `ARCHITECTURE.md` §6 (G7), `infra/README.md` |
| P-0002 | accepted preference: main ruleset, no CODEOWNERS, review optional | entry deleted | `infra/README.md` GitHub checklist item 7 (G8), `docs/agents/reviewer.md` (G8) |
| ADR 0002 / D-0002 / P-0003 | accepted by `agent-tool-neutral`: agent-free repository | file and entries deleted | `docs/standards/agent-tooling.md` (G3), `AGENTS.md` §8 |
| ADR 0003 / D-0003 | accepted by `agent-tool-neutral`: confirmation before deploy | file and entry deleted | `ARCHITECTURE.md` §6 and `infra/README.md` step 0 (G7), `docs/standards/security.md`, `docs/agents/reviewer.md` (task 2.6) |
| P-0001, Q9, changelog | superseded, resolved, log | deleted with the `history.yaml` content, including the P-0001 → P-0002 chain (outcome already in `ARCHITECTURE.md` §6) | git history |
| Q1–Q8 | open questions with `needed_by` triggers | **kept** (they are product choices, asked at their trigger) | registry |
| six specs | behaviour specs | retired (D4); behaviour mapped in D6 | standards, `ARCHITECTURE.md`, `docs/agents` |
| `openspec/changes/archive/` | archived changes | deleted | git history |

**What replaces the records:** the template tree keeps no decision records, and template changes edit the starting rules
directly (D3). The rules in the table are unchanged in substance. No accepted rule is weakened; the words that cited an ID
or an ADR file are replaced by the rule text, with one line of "Why" and, where it existed, the "Revisit when" trigger.

Architect review asks: is the exception stated plainly enough for the owner to confirm it at gate 0.5, is the template rule
in D3 adequate, and does any rule lose a constraint in the fold (D2)?

## D2. Fold map (record → rule text)

Each row says what the rule file says after the change. The rule keeps its meaning; only the citation changes.

| Record | Rule text kept in | Change |
|---|---|---|
| ADR 0001 / D-0001 | `ARCHITECTURE.md` §6 release bullet (G7) | the bullet states the rule in full: any developer with push access ships prod by pushing `vX.Y.Z` on `main`; no approval step; `prod` has no required reviewers; agents never push tags; the accepted risks are in `security.md`. Adds "Why: no single person blocks a release" |
| ADR 0001 / D-0001 | `ARCHITECTURE.md` §11 trade-off row | "Prod releases on trust (ADR 0001)" → "Prod releases on trust" |
| ADR 0001 / D-0001 | `AGENTS.md` §7 (line 68, link text `D-0001`), `infra/AGENTS.md` (Delivery bullet, line 31), `docs/agents/devops.md` (Responsibilities, line 10), `infra/README.md` (checklist intro line 181 and item 2 line 187), `docs/standards/security.md` (risk row, line 37), `CONTRIBUTING.md` (release row, line 55) | link `(ADR 0001)` / `(D-0001)` → `ARCHITECTURE.md` §6 |
| ADR 0001 / D-0001 | `.github/workflows/release.yml` line 2 (comment) | `(docs/adr/0001-…md)` → `(ARCHITECTURE.md §6)`. Comment only; see D7 |
| P-0002 | `infra/README.md` checklist item 7 (G8) | add: "No CODEOWNERS file. Review between people is optional; the reviewer role is the code-quality gate before merge in lanes M and L, not a deploy gate. Why: the ruleset keeps every change behind the checks." |
| P-0002 | `docs/agents/reviewer.md` Purpose (G8) | add the same "not a deploy gate" sentence |
| P-0002 | `CONTRIBUTING.md` change workflow step 6 (G8) | "Review" step names the reviewer role as the gate; human review optional |
| P-0001, Q9 | nothing | deleted with `history.yaml`, including the P-0001 → P-0002 supersede chain (D1); outcome already in `ARCHITECTURE.md` §6 ("no required reviewers") |
| ADR 0002 / D-0002 / P-0003 | `docs/standards/agent-tooling.md` (G3) | the rule "no tool-specific agent configuration committed; review checks it" with the example list of tool-specific paths (`.opencode/`, `opencode.json`, `.claude/`, `CLAUDE.md`, `.cursor/`, `.gemini/`, `.agents/`, `.github/agents/`, `.github/prompts/`, `.github/skills/`, `.github/copilot-instructions.md`), the sentence "No harness rule and no ignore-file entry enforce it (rejected by the owner); review catches a committed tool file", "Why" (agent-neutral, simpler, one tool excludes people), accepted losses (per-role permissions, automatic delegation, per-role models; the tool "ask" guards are replaced by the confirmation in `ARCHITECTURE.md` §6), and "Revisit when" (the three ADR 0002 triggers). Line 7 "(ADR 0002)" is dropped. ATN task 2.7 rewrote the file; this change adds the "Why and revisit" section |
| ADR 0002 / D-0002 | `AGENTS.md` §8 (ATN row) | `ADR 0002` link → `docs/standards/agent-tooling.md` |
| ADR 0002 / D-0002 | `docs/standards/security.md` accepted-risk row 40 (ATN D6 row 1) | the inline Markdown link "(ADR 0002)" in the risk column → "(`docs/standards/agent-tooling.md`)"; "Revisit trigger: ADR 0002" → "Revisit when: the team needs technically enforced per-role permissions (see `agent-tooling.md`)". The rest of the risk text and the mitigation stay word for word |
| ADR 0003 / D-0003 | `ARCHITECTURE.md` §6 confirmation bullet (ATN task 2.8) (G7) | keeps the current sentence word for word, with its list: "Future destructive or prod-affecting targets (IaC apply and destroy, image promotion to prod) confirm the same way." Adds: "Not an approval step: no one signs off and no reviewer is added to `prod`; the release rule above is unchanged. Known limit: anything can set `CI=true`, or run the deploy under a pseudo-terminal and type the name (a person, a script or an agent), so it is an accident guard, not a security control." (the same limit as the owner-accepted risk in `docs/standards/security.md` row 41) and "Revisit when: a deploy goes to the wrong environment because a script set `CI=true`, or the team needs a control that does not depend on an environment variable (for example a second person's approval); or the first infrastructure or promote target is added (Q6): its author follows this rule and records any different pattern as a decision." Drops "ADR 0003" |
| ADR 0003 / D-0003 | `infra/README.md` "What make deploy does" step 0 (line 138) (G7) | link `ADR 0003` → `ARCHITECTURE.md` §6. Adds the precise behaviour: "With a terminal attached, the typed answer decides, whatever `CI` is set to. With no terminal and no `CI=true`, the deploy is refused. The check runs before any file is read and before the host is contacted." |
| ADR 0003 / D-0003 | `docs/agents/devops.md` lines 18 and 41 | plain text "(ADR 0003)" → "(`ARCHITECTURE.md` §6)" |
| ADR 0003 / D-0003 | `docs/agents/reviewer.md` Process pass (task 2.6) | adds: a new target that applies or destroys infrastructure or data, or promotes an image to prod, and does not call `scripts/confirm.sh` → "changes requested" (ADR 0003 Consequences: "the reviewer checks the standing rule for new targets") |
| ADR 0003 / D-0003 | `AGENTS.md` §8 (ATN row) | `ADR 0003` link → `ARCHITECTURE.md` §6 |
| ADR 0003 / D-0003 | `docs/standards/security.md` accepted-risk row 41 (ATN D6 row 2) | the inline Markdown link "(ADR 0003)" in the risk column → "(`ARCHITECTURE.md` §6)"; the risk text, including the pseudo-terminal clause ("or runs it under a pseudo-terminal and types the name"), stays word for word, as does the mitigation; "Revisit trigger: ADR 0003" → "Revisit when: a deploy goes to the wrong environment because a script set `CI=true`, or a second person's approval is wanted (see `ARCHITECTURE.md` §6)" |
| ADR 0003 / D-0003 | `scripts/confirm.sh` header comment (ATN D4) | "(ADR 0003)" → "(ARCHITECTURE.md §6)"; the line 4 limit adds ", or run this under a pseudo-terminal and type the name" |
| ADR 0003 / D-0003 | `tools/harness/internal/deploy/confirm_test.go` header comment (ATN) | "(ADR 0003)" → "(ARCHITECTURE.md §6)" |
| all | `docs/adr/README.md` index rows | removed; the format, numbering and status rules stay for products |
| all | changelog in `history.yaml` | removed; git history is the record |

Product rules that mention ADRs (for example "architectural choices need a new ADR", `docs/standards/testing.md`
"superseding ADR", the `(ADR <NNNN>)` placeholder in `AGENTS.md` §4) stay: they describe what a product does. Only the
template's own citations change.

**Every citation in the tree has a task.** `grep -rnE "ADR 00|adr/00|D-000|P-000" --exclude-dir=.git --exclude-dir=changes .`
on 2026-12-24 (current tree, `agent-tool-neutral` content applied):

| File:line | Hit | Task |
|---|---|---|
| `docs/adr/0001-…`, `0002-…`, `0003-…` (all lines) | the ADR files | 3.1 |
| `docs/adr/README.md` 20–22 | index rows (relative links `0001-….md`, not matched by the pattern) | 3.1 |
| `docs/decisions/registry.yaml` 10–11, 17–47 | header and entries | 3.2 |
| `docs/decisions/history.yaml` 10–42 | P-0001, Q9, changelog | 3.3 |
| `ARCHITECTURE.md` 99, 102, 176 | ADR 0001, ADR 0003 links; §11 row | 2.1 |
| `docs/standards/agent-tooling.md` 7 | "(ADR 0002)" | 2.2 |
| `docs/standards/security.md` 37, 40, 41 | ADR 0001–0003 links and "Revisit trigger: ADR 000x" | 2.3 |
| `infra/README.md` 138, 181, 187 | ADR 0003 (step 0), ADR 0001 (checklist intro, item 2) | 2.4 |
| `infra/AGENTS.md` 31; `docs/agents/devops.md` 10, 18, 41; `.github/workflows/release.yml` 2 | ADR 0001 link; "(ADR 0003)" plain text; comment | 2.5 |
| `AGENTS.md` 68, 82, 83 | `D-0001` link; ADR 0002, ADR 0003 links | 2.7 |
| `CONTRIBUTING.md` 55 | ADR 0001 link | 2.8 |
| `CONTRIBUTING.md` 84 | "template decisions in the registry (from `D-0001`)" | 1.2 |
| `scripts/confirm.sh` 2 | "(ADR 0003)" comment | 4.1 |
| `tools/harness/internal/deploy/confirm_test.go` 1 | "(ADR 0003)" comment | 4.2 |
| `tools/harness/internal/check/check_test.go` (many) | harness test fixtures (`D-0001`, `P-0001`, `docs/adr/0001-go.md`, …) | none: fixtures, not citations; allowed in 5.5 |
| `AGENTS.md` 39 | `(ADR <NNNN>)` placeholder (not matched by the pattern; listed for completeness) | none: product wording; allowed in 5.5 |

## D3. Template-only protocol

**Marker convention.** Every text that only the template needs is one of two forms:

- **a single line** whose text starts with `**Template only:**` (after the comment sign `#`, or the list dash and quote of a
  quoted YAML string, that the file format needs). It is one source line, never hard-wrapped, so deleting the line removes all of it;
- **a section** whose heading carries the marker, for example `## Template only: Changing the template`. The section runs
  from that heading to the line before the next heading of the same or a higher level.

A product finds both with `grep -rn "Template only:" .` and removes each line and each whole marked section
(`new-product.md` step 3, task 2.10). No harness rule checks the marker (D5).

**Where the markers go and what they say** (text in the tasks, group 1):

- `AGENTS.md` §3 (memory protocol): one line: the template keeps no records; a template change edits the rule text
  (`CONTRIBUTING.md` "Template only: Changing the template"), and no ADR, registry entry or changelog line is written.
- `AGENTS.md` §5 (changing a rule): one line, which says that **in the template it replaces** the last sentence of §5
  ("Changing a starting rule in `ARCHITECTURE.md` or `docs/standards/` records the new choice as a decision"): a template
  change edits the rule text directly, records no decision, and the architect validates the edit in the change (see the
  process below); link to `CONTRIBUTING.md` "Template only: Changing the template". The §5 sentence itself stays for products.
- `CONTRIBUTING.md` "Changing a rule or a decision": one line after the **"Changing a starting rule"** paragraph, which says
  that **in the template it replaces** that paragraph with the section "Template only: Changing the template". The
  paragraph itself stays for products.
- `CONTRIBUTING.md` new section **"Template only: Changing the template"** (marked heading): the process.

  1. Open an OpenSpec change with `skip_specs: true` in its `.openspec.yaml` (next to `schema: spec-driven`). A template
     change has no spec deltas; without `skip_specs`, `openspec validate --strict` fails ("must have at least one delta").
     The proposal's "Decision change" section names the rule text to edit (not an ADR).
  2. Edit the starting rule files directly: `ARCHITECTURE.md`, `docs/standards/`, `AGENTS.md`, `docs/agents/`, and the harness
     rules together with `docs/standards/validation.md` (R-DOC-002).
  3. Write no ADR, registry entry, changelog line or spec delta. `skip_specs: true` (step 1) keeps
     `openspec validate --strict` passing with no deltas.
  4. Each new or changed rule carries a one-line "Why:" and, where a trigger to reconsider it exists, a one-line
     "Revisit when:".
  5. The architect validates the rule edit: a task in the change's `tasks.md`, with the verdict in the architect's handoff
     on the pull request. This takes the place of the ADR review; the pull request keeps it after the change folder is deleted.
  6. Review through the pull request, as in lanes M and L.
  7. Retire the change: `openspec archive <name> --yes` (with `skip_specs: true` it exits 0 with a warning; tested by the
     architect with openspec 1.14.1), then delete the archive folder in the same pull request. The template keeps no archive.
  8. The pull request and git history are the record.

  This change itself does not set `skip_specs`: it has REMOVED deltas (the six specs), and uses `retire_capabilities: true`
  instead (D4, task 9.2).

- `openspec/config.yaml` `context` (one line) and `rules.proposal` / `rules.design` (one line each, where they say "ADR"): the
  template records a decision change in the rule text, not an ADR.
- `docs/decisions/registry.yaml` header: `# **Template only:** the template keeps no entries; its starting rules live in
  ARCHITECTURE.md, docs/standards and AGENTS.md.` (one line). The product numbering ("A product repository records its own
  entries, numbered from D-0001, P-0001 and Q1") is a normal header comment, not marked. Q1–Q8 stay as product questions
  and need no marker.
- `docs/decisions/history.yaml` header: `# **Template only:** the template keeps no history.`
- `docs/adr/README.md`: replace the paragraph about inherited template ADRs with one line "**Template only:** the template has
  no ADR files; its starting rules are in ARCHITECTURE.md, docs/standards and the AGENTS.md files." and one unmarked
  product line "A product's ADRs start at 0001."
- `docs/standards/definition-of-done.md`: one marked line after each of the items "New or changed preferences and decisions
  are persisted" and "the OpenSpec change is archived by the planner".
- `docs/agents/architect.md` (Responsibilities) and `docs/agents/planner.md` (Responsibilities, "archive"): one marked line
  each, pointing to `CONTRIBUTING.md` "Template only: Changing the template".
- `README.md`: one marked line after the first paragraph: "The template keeps no decision records or specs; see
  `CONTRIBUTING.md` 'Template only: Changing the template'."
- `docs/standards/new-product.md` step 3: remove every marked line and every marked section (grep, convention above).
  Step 8: decisions start at D-0001, preferences at P-0001 (the registry is empty at product start). The checklist keeps Q1–Q8.

**What a product keeps.** The four starting rules (release on trust, agent-free repository, deploy confirmation, main ruleset
without CODEOWNERS), the process of AGENTS §3 and §5 including the last sentence of §5, `CONTRIBUTING.md` "Changing a rule
or a decision" including "Changing a starting rule" (product process), and the registry schema. Owner question Q-2 confirms
that products inherit the four rules.

## D4. Removal mechanics

- **ADR files:** `git rm docs/adr/0001-prod-release-by-developers.md docs/adr/0002-agent-free-repository.md
  docs/adr/0003-deploy-confirmation.md`. `docs/adr/README.md` (index rows removed, format kept) is required by R-STRUCT-001.
- **Specs:** retired through the CLI, not by hand. `openspec archive` refuses to empty a spec (`Spec must have at least
  one requirement`), but an explicit `retire_capabilities: true` in the change's `.openspec.yaml` retires the spec file
  and deletes it. Tested 2026-12-24 in a scratch copy: the spec file was removed, the change was archived under
  `openspec/changes/archive/<date>-<name>/`, and `openspec validate --all --strict` returned exit 0.
  Fallback if the CLI cannot be used: `git rm` the six spec directories and delete the change folder by hand; the outcome is
  the same.
- **`openspec/specs/.gitkeep`:** kept, so the directory exists in git for `openspec` and product repositories.
- **Archive:** `git rm -r openspec/changes/archive` after the retire step, which also removes `agent-tool-neutral` and this
  change's own archive copy.
- **Registry and history:** emptied in place (not deleted): R-STRUCT-001 requires `registry.yaml`; `history.yaml` stays,
  with empty lists, because `AGENTS.md` §1 and `new-product.md` name it.
- **Code comments:** `scripts/new-service.sh` line 21 ("Same rule as the spec") → cites `docs/standards/engineering.md`
  (G6); `tools/harness/internal/check/docs.go` line 22 ("(spec agent-roles)") → cites `docs/agents/README.md`;
  `scripts/confirm.sh` line 2 and `tools/harness/internal/deploy/confirm_test.go` line 1 (ADR 0003) → `ARCHITECTURE.md` §6.
- **`.github/workflows/release.yml`:** comment only (line 2). No `run:`, `permissions:`, `uses:` or trigger change.

## D5. Harness and validation

**No harness code or rule changes.** Checked against the rule list in `docs/standards/validation.md`:

| Rule | With zero records | Action |
|---|---|---|
| R-STRUCT-001 | files exist (ADR README, registry, history not required) | keep `docs/adr/README.md` and `openspec/config.yaml` |
| R-REG-001 | empty lists parse with `KnownFields` | none |
| R-REG-002, R-REG-003 | no ADR files, index with no rows | none |
| R-REG-004, R-REG-005 | nothing to check | none |
| R-REG-006 | history with empty lists | none |
| R-DOC-001 | 16 broken links (D2) | fix in group 2 |
| R-DOC-002 | rule list matches `validation.md` | none (no rule added or removed) |
| R-AGENT-001 | role files unchanged | none |
| others | not touched | none |

`skipDirs` keeps `openspec/changes/archive` (products have archives). `make spec-validate` (`openspec validate --all --strict`)
passes with zero specs and with the change itself.

**No new rule** that enforces "the template tree has no records". It would fail every product repository, and the
template/product difference is not in the tree, so the check would need a template mode (a new decision of its own).
Open question Q-5.

## D6. Traceability: every requirement of the six capabilities

After `agent-tool-neutral` is merged in, `openspec/specs/` has 48 requirements (agent-roles 10, delivery 12,
developer-bootstrap 6, project-memory 8, repo-validation 8, service-template 4). Each one maps to a location that states the
same behaviour. "Existing" means the location already states it; "G#" means a gap closed by a task in group 2; "ATN" means the
location is created by `agent-tool-neutral` and is present once it is archived.

Gaps:

| Gap | File and section | Change | Requirements |
|---|---|---|---|
| G1 | `AGENTS.md` §9 | approval names the tool; the diagnostic approves nothing; sudo commands go to the owner (one sentence) | AR-01 |
| G2 | `docs/agents/reviewer.md` Process pass | closed by `agent-tool-neutral`: the Process pass already gives "changes requested" for an orchestrator session that edits a file and for a verification handoff without `independent:` or from the producing session. No task here | AR-04, AR-10 |
| G3 | `docs/standards/agent-tooling.md` | "Why and revisit" section from ADR 0002 (rationale, accepted losses, revisit triggers), the rule sentence "no tool-specific agent configuration committed; review checks it", the example list of tool-specific paths, and "no harness rule and no ignore-file entry enforce it (rejected by the owner)" | AR-08 |
| G4 | `CONTRIBUTING.md` Prerequisites | bootstrap identifies Termux before generic Linux and prints `pkg install make` without calling `pkg`; `make doctor` names each missing command and exits non-zero; no installer is run | BS-01, BS-02, BS-04 |
| G5 | `ARCHITECTURE.md` §9 table | row "HTTP timeouts": read-header 10 s, read 15 s, write 15 s, idle 60 s, set on every server; tests assert them (values from `templates/go-service/internal/platform/server.go`) | ST-02 |
| G6 | `docs/standards/engineering.md` Repository conventions | `make new-service` accepts only `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, refuses a name that escapes `services/`/`apps/` or an existing folder, and changes nothing when it refuses | ST-04 |
| G7 | `ARCHITECTURE.md` §6; `infra/README.md` "What make deploy does" step 0; `docs/agents/reviewer.md` Process pass | release bullet with "Why" (ADR 0001); confirmation bullet keeps the list "(IaC apply and destroy, image promotion to prod)" word for word and adds "not an approval step", the known limit "anything can set `CI=true`, or run the deploy under a pseudo-terminal and type the name (a person, a script or an agent)" and "Revisit when" with both ADR 0003 triggers (wrong environment through `CI=true` or a second person's approval wanted; the first infrastructure or promote target, Q6); step 0 states that the terminal answer decides whatever `CI` is set to, that no terminal and no `CI=true` is refused, and that the check runs before any file is read or the host is contacted; the reviewer checks that new apply, destroy and promote targets call `scripts/confirm.sh` | DL-03, DL-11, DL-12 |
| G8 | `infra/README.md` checklist item 7; `docs/agents/reviewer.md` Purpose; `CONTRIBUTING.md` step 6 | no CODEOWNERS; review optional; reviewer role is the code gate, not a deploy gate | DL-07 |
| G9 | `infra/README.md` "Deploy" step 2–4 | the runner's copies of the SSH key, known-hosts file and env files are removed after the step, success or failure | DL-05 |

Requirements, with their location after the change (ID used in the REMOVED deltas):

| ID | Requirement | Location | Status |
|---|---|---|---|
| AR-01 | Owner approval before agent bootstrap | `AGENTS.md` §9; `CONTRIBUTING.md` Prerequisites; `docs/standards/agent-tooling.md` "Project tools" | existing; G1 (approval names the tool), G4 |
| AR-02 | Developer-tool checks run only when requested | `AGENTS.md` §9; `docs/agents/orchestrator.md` Responsibilities | existing |
| AR-03 | Separated roles | `docs/agents/README.md` role table; R-AGENT-001 (`validation.md`) checks sections and the fixed role set | existing |
| AR-04 | Orchestrated order of work | `AGENTS.md` §6; `docs/agents/README.md` Flow and Rules; `docs/agents/orchestrator.md` Stop conditions; `docs/agents/reviewer.md` Process pass (orchestrator edit) | existing |
| AR-05 | Conditional security review | `docs/standards/security.md` "Security review triggers"; `docs/agents/README.md` Separation rules; `docs/agents/reviewer.md` Security sanity | existing |
| AR-06 | Documentation ownership | `docs/agents/README.md` Rules for every role and Documentation map; `docs/agents/documentation.md`; `docs/agents/reviewer.md` Docs pass | existing |
| AR-07 | Human approval gates | `AGENTS.md` §7 (the only list); each role's "Human approval" section; `AGENTS.md` §6 (archiving needs no approval) | existing |
| AR-08 | Roles are tool-neutral | `docs/agents/README.md` (ATN); `docs/standards/agent-tooling.md` (ATN, rule sentence); `AGENTS.md` §8 (ATN row) | ATN; G3 |
| AR-09 | Lanes run without an agent tool | `docs/agents/README.md` "Without an agent tool" (ATN) | ATN |
| AR-10 | Independent verification | `docs/agents/README.md` handoff field `independent:` (ATN); `Handoff` sections of the four verification roles (ATN); `docs/agents/reviewer.md` Process pass (ATN) | existing |
| DL-01 | Pull requests are checked and scanned | `infra/README.md` CI workflows and Security scans; `ARCHITECTURE.md` §6 table | existing |
| DL-02 | Merges publish once and deploy to dev | `ARCHITECTURE.md` §6 flow and table; `infra/README.md` CI workflows and checklist item 3 (skip until `DEPLOY_HOST`) | existing |
| DL-03 | Tags release to prod | `ARCHITECTURE.md` §6 table; `infra/README.md` Release and Rollback | existing; G7 (rule text with "Why") |
| DL-04 | Deploy host keys are pinned | `infra/README.md` "Recording the host key" and Deploy step 4; `ARCHITECTURE.md` §6 bullet | existing |
| DL-05 | Deploy secrets are files on the host | `infra/README.md` Secrets and Deploy steps 2–4; `ARCHITECTURE.md` §6 and §7 | existing; G9 (runner copies removed) |
| DL-06 | Workflow dependencies are pinned and permissions are declared | `infra/README.md` CI section ("Every action is pinned"); `ARCHITECTURE.md` §6 bullet; R-CI-001, R-CI-002 | existing |
| DL-07 | Main is protected by a ruleset | `infra/README.md` checklist item 7; `docs/standards/new-product.md` step 6 | existing; G8 (no CODEOWNERS, review optional) |
| DL-08 | Release checks run before the deploy and fail closed | `infra/README.md` Release (tag format and ancestry check) and Deploy step 1 and 6; `docs/standards/security.md` risk row (fast fail, not a gate) | existing |
| DL-09 | Only humans push release tags | `AGENTS.md` §7; `ARCHITECTURE.md` §6 bullet ("Agents never push release tags"); `infra/README.md` Release; `docs/agents/devops.md` Responsibilities | existing |
| DL-10 | Prod and release tags are restricted in GitHub | `infra/README.md` checklist items 2 and 8 | existing |
| DL-11 | Deploys require a confirmation | `ARCHITECTURE.md` §6 (ATN); `infra/README.md` "What make deploy does" step 0 (ATN); `scripts/confirm.sh` (ATN); `Makefile` help (ATN); tests `TestConfirm` and `TestMakeDeploy_ConfirmsBeforeAnySSH` in `tools/harness/internal/deploy/confirm_test.go` (ATN) | ATN; G7 |
| DL-12 | Destructive targets use the same confirmation | `ARCHITECTURE.md` §6 (ATN bullet: future destructive targets); `docs/agents/devops.md` Allowed actions (ATN); `docs/agents/reviewer.md` Process pass (new targets call `scripts/confirm.sh`) | ATN; G7 |
| BS-01 | Native Make setup on supported hosts | `CONTRIBUTING.md` Prerequisites (Make row); `scripts/bootstrap.sh`; `tools/harness/internal/bootstrap` tests | existing; G4 |
| BS-02 | Termux host detection and Make setup | `CONTRIBUTING.md` Prerequisites (`pkg install make`, Termux note) | existing; G4 |
| BS-03 | Use the OS Make executable | `CONTRIBUTING.md` Prerequisites ("No private Make copy is installed"); `AGENTS.md` §9 | existing |
| BS-04 | Presence-only developer tool checks | `CONTRIBUTING.md` Prerequisites (`verify` row: presence, no version comparison) | existing; G4 (exit status, names) |
| BS-05 | Diagnostic-only bootstrap | `CONTRIBUTING.md` Prerequisites ("does not install packages … or invoke package managers") | existing |
| BS-06 | Prevent automatic Go toolchain downloads | `CONTRIBUTING.md` Go row; `docs/standards/engineering.md` (GOTOOLCHAIN bullet); `Makefile` | existing |
| PM-01 | Preference supersession metadata | `docs/standards/validation.md` R-REG-005; `docs/decisions/registry.yaml` header (status values) | existing |
| PM-02 | Preference enforcement metadata is validated | `docs/standards/validation.md` R-REG-004 | existing |
| PM-03 | Decisions are persisted in version control | `AGENTS.md` top paragraph ("the repository is the memory") and §3; `docs/standards/definition-of-done.md`; R-REG-002, R-REG-003 | existing; template-only marker (D3) |
| PM-04 | Instruction precedence | `AGENTS.md` §2 | existing |
| PM-05 | Controlled decision changes | `CONTRIBUTING.md` "Changing an accepted decision"; `AGENTS.md` §5; R-REG-005; `docs/agents/reviewer.md` Stop conditions | existing; template-only (D3) |
| PM-06 | Language overrides are explicit | `docs/standards/engineering.md` Go section; `services/AGENTS.md`; R-CAT-002 | existing |
| PM-07 | Current and historical memory are separate | `AGENTS.md` §1 step 1; registry and history headers; R-REG-006 | existing |
| PM-08 | Deferred choices are asked at their trigger | `docs/decisions/registry.yaml` `open_questions` (Q1–Q8 with `needed_by`); `docs/standards/new-product.md` "Rule for agents"; `AGENTS.md` top paragraph | existing |
| RV-01 | Single validation entry point | `Makefile` `check`; `AGENTS.md` §9; `docs/standards/validation.md` intro | existing |
| RV-02 | Validated rule set | `docs/standards/validation.md` table (R-AGENT-001 covers role definitions after ATN) | existing |
| RV-03 | Validation tooling meets the testing standard | `docs/standards/testing.md` "Current coverage-gated code"; `docs/standards/validation.md` "Other checks" (`make harness-test`) | existing |
| RV-04 | Bootstrap script stays executable | `docs/standards/validation.md` R-STRUCT-001 | existing |
| RV-05 | Compose publishing and socket rules are validated | `docs/standards/validation.md` R-COMPOSE-001 to -004; `infra/README.md` "Rules that the harness checks" | existing |
| RV-06 | Deployable Compose services drop capabilities | `docs/standards/validation.md` R-COMPOSE-005; `ARCHITECTURE.md` §7 Containers | existing |
| RV-07 | Dockerfile user and health check are in the shipped stage | `docs/standards/validation.md` R-IMG-001; `ARCHITECTURE.md` §9 Image row | existing |
| RV-08 | Active deployables are named in the architecture document | `docs/standards/validation.md` R-DOC-003; `docs/agents/README.md` Documentation map | existing |
| ST-01 | Generated services meet the runtime contract | `ARCHITECTURE.md` §9; `templates/go-service/AGENTS.md`; `docs/standards/testing.md` (≥ 80 %) | existing |
| ST-02 | Generated HTTP servers have timeouts | `ARCHITECTURE.md` §9 (new row) | G5 |
| ST-03 | Secrets are read from files | `ARCHITECTURE.md` §9 Secrets and §7; `infra/README.md` Secrets; `templates/go-service/README.md` | existing |
| ST-04 | Generation is safe | `docs/standards/engineering.md` (G6); `scripts/new-service.sh` (refusal behaviour); `CONTRIBUTING.md` daily commands | G6 |

Scenario-level gaps are covered by the gaps above (for example the `CI=true` path by G7; the orchestrator-edit scenario is
already in the reviewer's Process pass, G2). Scenarios with no automated check are verified by review (task 8.x) and marked as such.

## D7. Security review assessment

**Triggered.** Reasons, from `docs/standards/security.md#security-review-triggers`:

- **This standard:** `docs/standards/security.md` is edited (accepted-risk rows: link and revisit wording). The row says
  "any edit to this file or to accepted risks". No risk text, status or control changes; the reviewer confirms by diff.
- **Deploy scripts:** `scripts/confirm.sh` (from `agent-tool-neutral`) gets a comment-only change. The trigger names deploy
  scripts; the change does not alter behaviour. Triggered as a precaution, so the security-reviewer confirms it is
  comment-only.

**Not triggered:**

- `.github/workflows/release.yml`: one comment line. The "Secrets and config" trigger names `.github/workflows/**`
  *permissions*; no permission, trigger, step, `uses:` or secret changes. `.github/` is a lane-L path anyway (AGENTS §6).
- `infra/README.md`, `infra/AGENTS.md`, `docs/agents/*`, `ARCHITECTURE.md`, `CONTRIBUTING.md`, `AGENTS.md`: documentation
  only; no exposure, identity, data, container or supply-chain change.
- `tools/harness/internal/deploy/confirm_test.go`, `scripts/new-service.sh`, `tools/harness/internal/check/docs.go`: comments
  only.

The security-reviewer checks with `git diff` that these touch only comments and links, and that the two accepted-risk rows
keep their mitigation text. Owner approves the report and any newly accepted risk (AGENTS §7); this change accepts none.

## Owner answers (2026-12-24)

- **Q-1.** Product repositories remove every `Template only:` sentence at creation (`new-product.md` step 3 is extended).
  Recommendation: yes. **Answered:** yes, product repositories delete every `Template only:` line at creation.
- **Q-2.** Product repositories inherit the four starting rules: release on trust, agent-free repository, deploy
  confirmation, main ruleset without CODEOWNERS. Recommendation: yes; a product changes one of them only through its own ADR.
  **Answered:** yes, products inherit the four rules as starting rules (no ADR IDs).
- **Q-3.** The context and rejected alternatives of ADR 0001–0003 leave the tree. Each rule keeps one "Why" line and, where
  the ADR had one, a "revisit when" line. Recommendation: accept; the full text stays in git history.
  **Answered:** accept; one "Why" and one "revisit when" line per rule, full text in git history.
  Note (architect review, task 0.3): the records are deleted, not superseded (D1). Emptying `history.yaml` also drops the
  P-0001 → P-0002 supersede chain from the tree; it stays in git history only.
- **Q-4.** Template changes are deleted after merge, not kept as archive. The pull request and git history are the record.
  This change is archived once (to retire the specs), then its archive is deleted in the same pull request.
  Recommendation: accept. **Answered:** accept; template changes are deleted after merge, not archived.
  Note (architect review, task 0.3): this change is a one-time exception to the `AGENTS.md` §5 supersede and history steps
  (D1), confirmed by the owner at gate 0.5; later template changes follow D3 and need no exception. Deleting the
  archive also deletes `2026-12-17-prod-release-by-developers`, the change that recorded the P-0001 → P-0002 supersede.
- **Q-5.** No harness rule checks that the template tree has no records. A rule would fail every product repository; a
  template-mode switch would be a new decision. Recommendation: no rule. **Answered:** no harness rule.

These answers do not approve the proposal by themselves; the owner approved the proposal on 2026-12-24 (gate 0.5, after
the architect review of task 0.3), see `proposal.md` "Owner approval".

## Risks to watch

- The `R-DOC-001` link fixes (D2) and the R-DOC-002 pair (no rule added or removed) are the only ways this change can break
  `make check`. Re-run `make harness` after group 2.
- `retire_capabilities` must be set only in the change's `.openspec.yaml`, not in `openspec/config.yaml`.
- REMOVED deltas must name requirements exactly as they appear after `agent-tool-neutral` (task 0.1 checks the count and names).
- A template-only sentence left in a product repository is harmless to the harness, but agents would read it as a rule.
  Q-1 covers this.
- `make doctor` is not run by this change (AGENTS §9: only on explicit owner request).
