# Roadmap

Open work as of 2026-12-19, one section per snapshot, in the suggested order. [The issues](https://github.com/ygorPaulo074/layer-oriented-architecture/issues) are the current source and say when each item is done; [versioning](versioning.md) has the branches and the goals. Snapshots 1 to 4 lead to 0.2.0 and the fifth to 0.3.0.

## Snapshot 1: structure and agents

Branch `snapshot/1-structure`. The folders explain the project and agents are assigned by type of work.

| Issue | Item | Section |
|---|---|---|
| [#30](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/30) | agents by type of work and unit | §11.2 |
| [#29](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/29) | new project layout, with everything of the tool in `.lod/` | §4.4, §5.2 |
| [#28](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/28) | less structure for small projects | §5.2 |
| [#16](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/16) | internal clean-up | |

## Snapshot 2: reliable verification

Branch `snapshot/2-verification`. A passed build means that something was verified.

| Issue | Item | Section |
|---|---|---|
| [#25](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/25) | build reports "not verified" when no test ran | §7.4 |
| [#27](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/27) | rulebook text matches the reaction level | §11.1 |
| [#3](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/3) | `RULEBOOK.md` regenerated from `policies.json` | §11.1 |
| [#1](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/1) | health of domains and flows derived from their members | §4.2, §6.3 |
| [#26](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/26) | layer boundaries in code imports | §13.2 |
| [#11](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/11) | coverage evidence for links between rules and code | §9.2 |
| [#12](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/12) | semantic adapters for `env`, `keychain` and `local` | §7.5 |
| [#13](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/13) | migration plans for public data schemas | §10.5 |
| [#14](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/14) | fewer assertions inside a test | §11.1 |

## Snapshot 3: starting a project

Branch `snapshot/3-start`. An AI starts and models a project; the person answers little.

| Issue | Item | Section |
|---|---|---|
| [#23](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/23) | debate: simpler wizard and project life cycle | §16.4 |
| [#17](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/17) | `init` without the example by default | §16.4 |
| [#24](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/24) | start and model a project by command | §16.6 |

## Snapshot 4: panel and demonstration

Branch `snapshot/4-panel`. Errors are found and followed in a page.

| Issue | Item | Section |
|---|---|---|
| [#20](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/20) | how the audit page is opened | §13.3 |
| [#19](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/19) | audit page with the layers as a tree | §13.3 |
| [#22](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/22) | errors managed in the web panel | §13.3 |
| [#5](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/5) | `tooling` turns the MCP server, the UI and the report on and off | §1.4, §13.3 |
| [#21](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/21) | configuration form in `ui` | §13.3 |
| [#18](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/18) | demonstration with two projects | §16.5 |

## Snapshot 5: trail and governance

Branch `snapshot/5-trail`. What the configuration accepts about the trail and decisions has effect.

| Issue | Item | Section |
|---|---|---|
| [#2](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/2) | agent changelogs and diaries in the configured trail folder | §5.2, §11.2 |
| [#4](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/4) | violations at level `warn` in the digest | §7.4 |
| [#6](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/6) | `proposals.approver` and `report_to_dev` | §11.4 |
| [#9](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/9) | database and collector destinations for the trail | §12, §12.1 |
| [#10](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/10) | trail classes, rotation, retention and window collection | §12, Appendix A |
| [#15](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/15) | recording module for other languages | §5.3, §14 |

## Release 1.0.0

Its objectives are issues #32 to #37, described in [versioning](versioning.md#100).
