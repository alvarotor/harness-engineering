# Starting a product

This repository is a **template**. Each product is a **new repository** created from it. This repository
never holds a product's code, decisions or specs. Product choices are **open questions** in
[`docs/decisions/registry.yaml`](../decisions/registry.yaml) with a `needed_by` trigger.

Product repositories do not receive later harness changes automatically. Port them by hand when useful.

## Checklist: create a product repository (owner, manual)
1. **Create the repository from this template** (GitHub "Use this template"). It starts with fresh history.
2. **Rename the project slug**: `make rename slug=<product-slug>` (kebab-case). It replaces the kebab, snake and
   UPPER_SNAKE forms of the current slug (the Compose project `name:`) in every text file: Go module paths, image
   names, Compose project and network, `<SLUG>_SECRETS_DIR`, the deploy folder on the host, proto packages and docs.
   Run it once, before any product code, then review `git diff`. The `tools/harness` folder and `harness` command keep their names.
3. **Remove template-only wording**: the "reusable base" and "template" statements in `AGENTS.md`, `ARCHITECTURE.md`,
   `openspec/config.yaml` and this file are replaced with the product's own status. Keep the generic harness rules.
   Then find the template-only markers with `grep -rn "Template only:" .` and remove them:
   - delete every line whose text starts with `**Template only:**` (after a comment sign `#`, or the list dash and quote of a quoted YAML string);
   - delete every section whose heading carries the marker (for example `## Template only: Changing the template` in
     `CONTRIBUTING.md`), from the heading to the line before the next heading of the same or a higher level.
   Afterwards the grep finds only this step.
4. **Choose the product's license** with the owner. The template is Apache-2.0 (`LICENSE`, `NOTICE`): keep it, or
   replace `LICENSE` with the product's own and keep the template's attribution in `NOTICE` (Apache-2.0 section 4).
   Record the choice as a decision.
5. **Run `make check`** and record the result.
6. **GitHub setup (owner, manual):** before any secret is stored (at the latest before the first production release), the owner applies the [GitHub setup checklist](../../infra/README.md#github-setup-checklist-owner-once-before-any-secret-is-stored) in `infra/README.md` to this repository. Apply the whole checklist except items **3, 4 and 10** (host and deploy settings, waiting for Q6) and item **11** (template only: product repositories leave it off). Check the GitHub plan first: on a private repository, rulesets and the environments' secrets, variables and deployment branch/tag rules need a paid plan (GitHub Pro, Team or Enterprise); a public repository has them for free. The owner sets these settings by hand; the repository cannot verify them.
7. **Review the accepted risks** in [`security.md`](security.md#known-accepted-risks-template-defaults) with the owner:
   they are template defaults until the owner confirms them for this product.
8. **Answer Q1 with the owner** (product, users and roles, tenancy). The product's registry starts empty: its first
   decision is D-0001 and its first preference P-0001; the template's open questions Q1–Q8 stay as its questions.
   Record the answer as a decision in the registry
   (and an ADR when architectural), then move the question to `history.yaml` as resolved. Answer the other open
   questions only when a first slice needs them (their triggers: see the section below).
9. **Write the product's first OpenSpec proposal** (`openspec new change <name>`), lane L. This is the first change in the repo.
10. **Start with a few coarse services**. Each new service is lane L and needs its catalog entry (`planned`),
   its business domain and a `make new-service name=<kebab-case>`.

## Rule for agents
Before starting work that reaches an open question's `needed_by` trigger, the orchestrator **stops and asks the
owner**, offering 2–3 options with their trade-offs. The owner's answer is recorded by the architect as a decision (registry + ADR when architectural); the
question moves to `history.yaml` as a resolved question. Work continues only after that.

## First product session (Q1)
Triggered by the first product feature, service or frontend. Ask, in this order:
1. **Product:** what it does, who uses it, B2B or B2C, single or multi-tenant.
2. **Users and roles:** which roles exist and what each may do.
3. **First domains:** the business domains of the first services, with owned data.
4. **Slug and domain:** rename the slug (checklist step 2); public domain and email provider (Q2) if known.
5. **Which deferred choices the first slice needs now** (the other open questions); decide only those.

Then a lane-L change records the decisions, adds `planned` catalog entries, and adds the product-specific
templates (identity, frontend, messaging adapter) the decisions need.

## Deferred choices and their triggers
The open questions, each with its `needed_by` trigger, are listed in `open_questions` in
[`docs/decisions/registry.yaml`](../decisions/registry.yaml). That list is the source; this file does not copy it.
