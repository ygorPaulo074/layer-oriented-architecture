# Implementation against ARCHITECTURE.md (draft 0.1)

Found by reading schemas and code; "missing" means it was not found, not that each item was executed. The tool was first built on an older specification and **does not conform** yet: the `blueprint.json` of Appendix A is rejected by `check`.

## Unmet requirements

| Requirement | Today |
|---|---|
| §12.1 hash chain, checkpoints in the lock, mandatory verification that always blocks | nothing |
| §12.1 trail data must not be committed | the generated `.gitignore` does not exclude it |
| §11.1 enforced policies; §11.3 conformance checking | every policy is guidance |
| §13.1 acknowledgment for externals marked `never` | missing |
| §6.3 `conflicting` health | never set |
| §7.2 suggestion above a limit; violation at limit × `extreme_factor` | `extreme` is one absolute number |

## Incompatible formats

| Item | Specification | Tool |
|---|---|---|
| Layers | `author` + `approval` | `governance` |
| Reactions | `reactions.default` / `overrides[scope]` | `levels.default` / `areas[area, check]` |
| Rule | `executable {form, ref}`, `revision` | `verification` list, no `ref` |
| Agents | `propose_only` | rejected by the schema |
| Tooling | `tooling` | `bonus` |
| Trail record | `prev`/`hash`, `classes`, `windows` | other format |
| Decision (example) | `outcome`, `master-ai` | `decision`, `master_ai` |
| Version | `arch_version` (Appendix A) | `tool_version` |

## Missing functions

`consult` (§5.4), `package` and `version.json` (§14), `mcp config --client` (§13.4), profiles changing behavior (§7.3).

## Suggested order

1. Exclude trail data in `.gitignore`.
2. Align blueprint and manifest formats before the first release.
3. Trail integrity.
4. Agent conformance checking.
5. Missing functions.
