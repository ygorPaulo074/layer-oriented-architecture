# Handoff: the remaining work, as it was planned

This file describes where `arch-lod` stands and how the previous assistant (Claude Code) intended to continue. It is context, not a set of orders: whoever continues can choose a different path.

## Where things stand (2026-12-18, commit `cecb7a9`)

The tool was first built on an earlier specification and is being brought in line with `ARCHITECTURE.md`, which the developer considers the guide of the project. The developer asked to be told about ambiguities in it.

Already aligned:

- layers declare `author` and `approval`;
- rule and unit revisions are numbers; `conflicting` health was removed from the specification;
- trail data is ignored by git, keeping `trail/agents/` and `trail/module/`;
- `reactions.default` and `overrides[scope]`;
- `limits.extreme_factor`, with suggestions below the threshold;
- `init` reads the published version list; the semantic phase exists (experimental).

`go vet ./...` and `go test ./...` passed on Windows at this commit. The last CI run seen green was commit `23845d0`; the runs of `7969dc7` and `cecb7a9` were still pending when this was written.

## Working conventions so far

- Everything in the repository is in English; the developer writes in Portuguese.
- Tests were written first, and each decision was appended to `docs/decisions.md` (currently up to D84).
- On Windows, Go is at `C:\Program Files\Go\bin`. `ARCH_LOD_BIN` pointed at a compiled binary runs the conformance suite against it.
- `ARCH_LOD_RELEASES_URL=off` keeps `init` away from the network in tests.
- The conformance cases under `conformance/cases/` usually need updating together with any format change.

## Remaining formats

This was going to be the next large step, because other items depend on it and nothing is released yet, so no migration is needed. The Appendix A example of `blueprint.json` is still rejected by `check`; making it a conformance case seemed a good way to know when this step is finished.

| Item | Specification | Tool today | Idea |
|---|---|---|---|
| Rules | §6.1: `executable {form, ref}`; no form or missing `ref` means `unverified` | `verification` list | Accept one object or a list, since a rule may declare several forms but the example shows one |
| Profiles | §7.3, Appendix A | `environments[{id, profile}]` | Replace with `profiles`; `init`, the wizard and `log --env` are affected |
| Agents | §11.2 `propose_only` | refused by the schema | Accept it; enforcement belongs to the verifier |
| Proposals | Appendix A `proposals {approver, report_to_dev}` | `approver` | Replace |
| Tooling | §13.3 `tooling` | `bonus` | Rename |
| Version | Appendix A `arch_version` | `tool_version` | Keep both: §16.2 needs the pinned tool version |
| Decisions | Appendix B: `outcome`, `dec.0042`, `prop.0017`, `master-ai`, `ts` | `decision`, `d1`, `p1`, `master_ai` | Follow the appendix |
| Trail settings | Appendix A: `destinations[{id, rotation, connection}]`, `classes`, top-level `windows` | `window_seconds`, `env_var` | Do it together with the trail work |
| Deployables | §15.3 and Appendix A | close to the appendix | Compare field by field |

## Trail integrity (§12.1)

The intended approach:

- add `prev` and `hash` to each record, one chain per trail file, in `internal/logline`, safe when several processes write (a lock file per trail file was the likely choice);
- adopt the record shape of Appendix B (`schema: "trail/1.0"`, `ts`, `environment`) in the same change;
- `lock` writes the head hash of each file to `lock.json`;
- build phase 0 verifies chains and checkpoints. A break always blocks, ignoring reaction levels and `disabled_phases`. A missing file is `unavailable` and blocks only on the authoritative destination;
- the report says, per destination, whether there is prevention or only detection.

The semantic verdict cache lives in the trail, which is now outside git; on a fresh checkout verdicts are asked again, which costs money. That may be worth telling the developer.

## Agent conformance (§11)

A verifier that compares the git diff with each agent's `areas` and `propose_only`, reports version fields changed by agents and generated files written by them, runs tests before and after to detect weakening, checks the lock hash in the changelog and counts attempts. In `block` mode it reads configuration and rulebook from the base version and takes the identity from the platform. Today every policy is only guidance.

## Missing commands

`consult` (§5.4), `package` with `version.json` (§14) and `mcp config --client` (§13.4), plus the "changes since the previous period" section of the DIGEST (§12).

An agent had started these before being stopped. Its **uncommitted and untested** draft is in `.claude/worktrees/agent-a5982d2efde7b5555/` on the developer's machine (branch `worktree-agent-a5982d2efde7b5555`): `internal/pack/`, `internal/gen/consult.go` and `changes.go`, `internal/mcp/config.go`, `internal/cli/access.go`, and conformance cases. It is based on commit `0a542d9`, before the latest format changes. Another worktree (`agent-ab83b4f62a85db37c`) holds only trail tests.

## Smaller behaviors

- Explicit acknowledgment for externals with `verified_against_real: never` (§13.1).
- Profiles changing runtime behavior only (§7.3).
- Database and collector destinations (§12), preferably through an adapter process so that no database driver enters the core.
- Repository model question in `init` (§16.4).
- The trail recording module in `trail/module/` (§12.1, §14), which does not exist.

The task list in `docs/agent-tasks.md` covers most of these with line references; the line numbers may have shifted slightly.

## Ambiguities seen in the specification

| Point | Ambiguity | Choice made or intended |
|---|---|---|
| §6.1 and §9.1 | revision was a hash, markers only take digits | Developer decided: a number |
| §6.3 | `conflicting` had no definition | Developer agreed to remove it |
| §11.4 and appendices | "master AI", `master`, `master-ai` | `master` in the blueprint, `master-ai` in records |
| §16.2 and Appendix A | the example has only `arch_version` | Keep `tool_version` too |
| §7.4 | a failing test is always `failed`, exit code not stated | Exit follows the reaction level of the area |
| §7.4 | "most specific area" is not defined | Most literal characters; a tie goes to the last |

## Release and site

No release exists. `scripts/release.sh` builds the binaries and `SHA256SUMS` into `dist/release/`; publishing is manual, as a GitHub release `v<version>`. The developer chose to have the project aligned first, so no release was made.

The GitHub Pages content is to be written in `site/` (a placeholder is there) following the developer's description. Pages is not enabled and there is no publishing workflow.
