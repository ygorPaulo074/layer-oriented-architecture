# Implementation against ARCHITECTURE.md (draft 0.1)

What differs from the specification as of 2026-12-19, by reading the specification and the code. Tests cover what is implemented. Each open difference has an issue, except those marked optional or by design.

## Not implemented

| Section | Item | Issue |
|---|---|---|
| §4.3 to §5.3, §14, §16.2 | the layout: one named file per unit, engines in `node.json`, optional domain, `.lod/`, and its migration by `upgrade`. The tool still uses the layout of 0.1.0 (`manifest.json`, `core/domain/<domain>/node/<node>/engine/<engine>/`, `periphery/`) | [#29](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/29) |
| §1.4, §13.3 | `tooling` is accepted, but does not turn the MCP server, the UI or the report off | [#5](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/5) |
| §5.1 | no command acts on all instances of `workspace.json` | optional |
| §7.4 | violations at level `warn` are not highlighted in the digest | [#4](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/4) |
| §7.5 | only the `client` connection has an adapter; `env`, `keychain` and `local` need one from the project, and the wizard does not store a key | [#12](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/12) |
| §9.2 | coverage evidence: every link is reported `weak` | [#11](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/11) |
| §10.5 | migration plans and their tests are not checked; a changed data schema only suggests a major version | [#13](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/13) |
| §11.4 | `proposals.approver` and `report_to_dev` are stored and ignored | [#6](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/6) |
| §12 | database and collector destinations are skipped with a message when recording | [#9](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/9) |
| §12, Appendix A | `classes`, `rotation`, `retention` and `collect` are accepted and not enforced; only the first window is used | [#10](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/10) |
| §15 | no verification specific to Terraform, Docker or Ansible | by design: a project adapter can do it |

## Partly met

| Section | Item | Missing | Issue |
|---|---|---|---|
| §4.2, §6.3 | health | a domain or flow without findings of its own is always `unverified`, whatever its members | [#1](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/1) |
| §5.2, §11.2 | agent changelogs and diaries | always in `trail/agents`, even with another trail folder | [#2](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/2) |
| §5.3, §14 | recording module | Node only | [#15](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/15) |
| §6.1 | `human_review` | recorded in the trail, which is not versioned, so another checkout does not see it | by design (D98) |
| §11.1 | anti-weakening | sees removed test files and cases that stopped running, not fewer assertions inside a case | [#14](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/14) |
| §11.1 | `RULEBOOK.md` | written only by `init`; nothing reports it as outdated | [#3](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/3) |
| §11.3 | agent identity | given by the caller (`--agent`); the pipeline must take it from the platform | by design (D95) |

## Experimental in the specification

OpenFastTrace output ([verified](progress.md)) and the semantic phase exist. Visual rules, one database schema per node, importing another instance and OpenTelemetry do not.

## Ambiguities in the specification

| Point | Ambiguity | Choice |
|---|---|---|
| §11.4 and appendices | "master AI", `master`, `master-ai` | `master` in the blueprint, `master-ai` in records |
| §7.4 | "most specific area" is not defined | most literal characters; a tie goes to the last |
| §7.4 | exit code of a failed test | follows the reaction level of the area |
| Appendix A | no `schema_version` or `tool_version` | both stay required |
| §12.1 | how a destination is declared authoritative | `authoritative: true` in the destination |
| §11.2 | where the attempt ceiling is set | `attempts` in the blueprint |
| §7.3 | which fields are sensitive | in `audit` detail everything in input and output is masked except allowed keys |
| §11.1 | "the build compares" the lock hash and the changelog | done by `verify`, which knows the base and the agent |

Open: semantic verdicts are cached in the trail, outside git, so a fresh checkout asks the AI again, which may cost money.
