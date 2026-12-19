# Implementation against ARCHITECTURE.md (draft 0.1)

Compared section by section on 2026-12-18, by reading the specification and the code. Tests cover what is implemented; this list is what differs.

## Not implemented

| Section | Item |
|---|---|
| §12 | database and collector destinations: accepted in the blueprint, skipped with a message when recording |
| §12, Appendix A | `classes`, `rotation`, `retention` and `collect` are accepted and not enforced; only the first window is used |
| §7.5 | only the `client` connection has an adapter; `env`, `keychain` and `local` need one from the project, and the wizard does not store a key |
| §9.2 | coverage evidence: every link is reported `weak` |
| §10.5 | migration plans and their tests are not checked; a changed data schema only suggests a major version |
| §5.1 | no command acts on all instances of `workspace.json` (optional) |
| §15 | no verification specific to Terraform, Docker or Ansible; a project adapter can do it |

## Partly met

| Section | Item | Missing |
|---|---|---|
| §11.1 | anti-weakening | sees removed test files and cases that stopped running, not fewer assertions inside a case |
| §11.3 | agent identity | given by the caller (`--agent`); the pipeline must take it from the platform |
| §6.1 | `human_review` | recorded in the trail, which is not versioned, so another checkout does not see it |
| §5.3 | recording module | Node only |

## Experimental in the specification

OpenFastTrace output and the semantic phase exist. Visual rules, one database schema per node, importing another instance and OpenTelemetry do not.
