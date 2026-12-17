# Design

## Decisions

### D1. Decision records: how they enter this change
The architect wrote Q9, P-0001 and two changelog lines. The owner approved them on 2026-12-16 (proposal, decision A).
They stay as written in this change. Change `prod-release-by-developers` (archived right after this one) supersedes
P-0001 and resolves Q9; this change does not edit them.

### D2. `new-product.md` deferred-choices table: pointer (decided, owner answer B)
The Q1–Q8 table is replaced by one sentence that points to `open_questions` in `docs/decisions/registry.yaml`. The
registry already holds each ID, question and `needed_by`, so a copy in the standard would drift.

### D3. Step 6 "GitHub setup" is a pointer to the whole checklist (decided, owner answers C, C2, 1 a)
Step 6 points to the "GitHub setup checklist" in `infra/README.md` and does not copy it. It covers the whole checklist
**except items 3, 4, 10 and 11**:
- items 3, 4, 10: host and deploy settings (variables, secrets, host prerequisites), which wait for Q6;
- item 11 "Template repository": this template only; product repositories leave it off.

The checklist is the single record, so the setting it did not state is written into it (not into the step):
item 7 (ruleset `main`): **no bypass actors, admins included**.

Items 12 and 13, in brief: item 12 makes the owner approve CI runs of pull requests from people without write access;
item 13 is what `R-CI-001` checks, enforced by GitHub.

The step's plan note is rewritten by `prod-release-by-developers` (owner item (c)).

### D3a. Why `check` and `security`
- Item 7 requires status checks **`check`** and **`security`**, the two jobs of `.github/workflows/pr.yml`. Neither
  job sets a `name:`, so the check names equal the job ids. Task 2.3 checks this.
- "0 required approving reviews" (item 7) is kept: a developer merges their own pull request; human review is optional.

### D3b. The "Configured on" line (`infra/README.md`)
This change adds one sentence: the setting added on 2026-12-16 (item 7) is set only once the owner confirms it, and the
owner then updates the line. The date and item list are not changed.

### D4. Security review trigger: TRIGGERED
The change edits `infra/README.md`, the checklist for GitHub Environments, secrets and ruleset settings
(`docs/standards/security.md`, trigger row "Secrets and config": GitHub Environments usage). The security-reviewer
reviews it after the implementer and before the reviewer step; the owner approves the report (AGENTS §7).
`security.md` itself is not edited by this change.

### D5. Step placement
New step 6 after "Run `make check`" (step 5); old steps 6–9 become 7–10. Nothing refers to those numbers; the only
"checklist step" reference, "checklist step 2", keeps its number.

### D6. Generic wording
Replace each hard-coded range with generic text (grep `Q[1-9]\s*[–-]\s*Q[1-9]`):

| File | Now | Replace with |
|---|---|---|
| `AGENTS.md` line 8 | `(Q1–Q8)` | `(in the registry)` |
| `ARCHITECTURE.md` line 5 | `(Q1–Q8 in` + the registry link | `(the open questions in` + the registry link |
| `ARCHITECTURE.md` line 168 | `must answer Q1–Q8` | `must answer the open questions in the registry` |
| `openspec/config.yaml` line 13 | `deferred choices Q1-Q8 are asked` | `deferred choices (open questions in the registry) are asked` |
| `openspec/config.yaml` line 22 | `(Q1-Q8)` | `(in the registry)` |
| `docs/standards/new-product.md` line 24 | `Answer Q2–Q8 only when` | `Answer the other open questions only when` |
| `docs/standards/new-product.md` line 41 | `(Q3–Q8)` | `(the other open questions)` |
| `docs/standards/new-product.md` table | table Q1–Q8 | one pointer sentence (D2) |
| `docs/agents/architect.md` line 16 | `(Q1–Q8)` | `(in the registry)` |
| `docs/agents/orchestrator.md` line 12 | `(Q1–Q8 in the registry)` | `(in the registry)` |

Q1- or ID-specific references (not ranges) stay, as do the archived changes.

### D7. Timing of the GitHub setup
Step 6 says the setup is completed **before any secret is stored, at the latest before the first production release**
(a `vX.Y.Z` tag). The first deadline matches the checklist's own heading: dev secrets (Q6) usually come before the first
release, and items 1, 5 and 9 protect them (security review Low 1, fixed with owner approval on 2026-12-17). The
second matches scenario "Ruleset not set yet".

## Risks
- The pointer: the list is one click away in the registry. Accepted (D2).
- GitHub settings are not verifiable from the repository. The checklist in `infra/README.md` is the single record.
- Step 6 links to the checklist by anchor; the harness checks only that files exist. **Accepted by the owner on
  2026-12-17** (item (b)).
- If `pr.yml` job ids change, `check` and `security` in the checklist must change too. Task 2.3 greps the ids.
