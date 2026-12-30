# Service catalog

[`services.yaml`](services.yaml) is the single source for what deployables exist, which
data they hold, and what they depend on. `tools/harness` validates it (catalog-*).

- Add the entry **in the OpenSpec change that approves the service**, as `status: planned`.
- Switch it to `active` in the change that lands the code.
- No `owner` field: anyone with write access works on any deployable
  ([`AGENTS.md` §7](../../AGENTS.md#7-roles-and-approvals)). Add one with a `CODEOWNERS` file when teams own parts of
  the repository.
- `personal_data` must list every personal-data field stored. It is the GDPR inventory.
- `depends_on` lists runtime dependencies on other deployables (sync calls, JWKS, events consumed).

## Dependency overview (current)

No deployables yet (the product is not chosen, Q1). Add a Mermaid `flowchart` here with the first entries.
