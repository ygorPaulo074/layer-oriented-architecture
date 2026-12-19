# Implementation against ARCHITECTURE.md (draft 0.1)

Found by reading schemas and code; "missing" means it was not found, not that each item was executed. The tool was first built on an older specification and **does not conform** yet: the `blueprint.json` of Appendix A is rejected by `check`.

## Unmet requirements

| Requirement | Today |
|---|---|
| §12.1 hash chain, checkpoints in the lock, mandatory verification that always blocks | nothing |
| §11.1 enforced policies; §11.2 `propose_only`; §11.3 conformance checking | every policy is guidance |
| §11.2 attempt ceiling | only the failure signature |

## Incompatible formats

| Item | Specification | Tool |
|---|---|---|
| Rule | `executable {form, ref}`, `unverified` without it | `verification` list, no `ref` |
| Profiles | `profiles` | `environments` |
| Trail record and settings | `prev`/`hash`, `classes`, `windows` | other format |
| Decision | `outcome`, `dec.0042`, `prop.0017`, `master-ai` | `decision`, `d1`, `p1`, `master_ai` |

The Appendix A `blueprint.json` is rejected until these are aligned.

## Missing functions

`consult` (§5.4), `package` and `version.json` (§14), the trail recording module, database and collector destinations (§12), profiles changing behavior (§7.3), repository model question (§16.4).
