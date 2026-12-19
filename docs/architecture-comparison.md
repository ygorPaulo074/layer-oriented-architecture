# Implementation against ARCHITECTURE.md (draft 0.1)

Found by reading schemas and code; "missing" means it was not found, not that each item was executed. The tool **does not conform** yet.

## Unmet requirements

| Requirement | Today |
|---|---|
| §11.1 enforced policies; §11.2 `propose_only`; §11.3 conformance checking | every policy is guidance |
| §11.2 attempt ceiling | only the failure signature |
| §12.1 rejection of `trail/**` changes made under an agent identity | depends on §11.3 |

## Partly met

| Requirement | Missing |
|---|---|
| Rule forms (§6.1) | recording a `human_review` in the trail |
| Profiles (§7.3) | they are written and accepted; nothing changes at run time |
| Trail settings (§12, Appendix A) | classes, rotation, retention and collection are accepted, not enforced; only the first window is used |

## Missing functions

`consult` (§5.4), `package` and `version.json` (§14), the trail recording module, database and collector destinations (§12), profiles changing behavior (§7.3), repository model question (§16.4).
