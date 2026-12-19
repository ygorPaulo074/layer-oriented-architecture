# Handoff: the remaining work, as it was planned

This file describes where `arch-lod` stands and how the previous assistant (Claude Code) intended to continue. It is context, not a set of orders: whoever continues can choose a different path.

## Where things stand (2026-12-18, after decision D89)

The tool was first built on an earlier specification and is being brought in line with `ARCHITECTURE.md`, which the developer considers the guide of the project. The developer asked to be told about ambiguities in it.

Already aligned:

- layers declare `author` and `approval`;
- rule and unit revisions are numbers; `conflicting` health was removed from the specification;
- trail data is ignored by git, keeping `trail/agents/` and `trail/module/`;
- `reactions.default` and `overrides[scope]`;
- `limits.extreme_factor`, with suggestions below the threshold;
- `tooling`, `proposals`, `propose_only` (accepted, not enforced) and `arch_version`;
- `init` writes `arch_version` (D89);
- `mcp config --client`, DIGEST changes, `acknowledged_externals`;
- `init` reads the published version list; the semantic phase exists (experimental).

`go vet ./...` and `go test ./...` passed on Windows. The developer checks the CI runs.

## Working conventions so far

- Everything in the repository is in English; the developer writes in Portuguese.
- Tests were written first, and each decision was appended to `docs/decisions.md` (currently up to D89).
- On Windows, Go is at `C:\Program Files\Go\bin`. `ARCH_LOD_BIN` pointed at a compiled binary runs the conformance suite against it.
- `ARCH_LOD_RELEASES_URL=off` keeps `init` away from the network in tests.
- The conformance cases under `conformance/cases/` usually need updating together with any format change.

## Remaining formats

This was going to be the next large step, because other items depend on it and nothing is released yet, so no migration is needed. The Appendix A example of `blueprint.json` is still rejected by `check`; making it a conformance case seemed a good way to know when this step is finished.

| Item | Specification | Tool today | Idea |
|---|---|---|---|
| Rules | §6.1: `executable {form, ref}`; no form or missing `ref` means `unverified` | `verification` list | Accept one object or a list, since a rule may declare several forms but the example shows one |
| Profiles | §7.3, Appendix A | `environments[{id, profile}]` | Replace with `profiles`; `init`, the wizard and `log --env` are affected |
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

`consult` (§5.4) and `package` with `version.json` (§14).

An agent had started these before being stopped. Its **unfinished and untested** draft is kept on the local branch `worktree-agent-a5982d2efde7b5555` of the developer's machine (not pushed): `internal/pack/`, `internal/gen/consult.go`, `internal/cli/access.go` and conformance cases. It is based on commit `0a542d9`, before the latest format changes. Branch `worktree-agent-ab83b4f62a85db37c` holds only trail tests.

## Smaller behaviors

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

The GitHub Pages site is in `site/` and is published by `.github/workflows/publish-docs.yml`.

## What is left to finish the project

A suggested order; each step leaves the tests passing and can be committed on its own. Details of each item are in the sections above and in `agent-tasks.md`.

### Active request: binary distribution and release-backed documentation

The developer added a distribution task after this plan. Finish it before the older steps below. Its constraints are: use semantic GitHub Releases as the version source; do not create a tag or release; do not alter existing verification workflows; write project content in English; validate with `go vet ./...`, `go test ./...` and `goreleaser check`; commit in small, coherent changes and push them only after implementation is complete. The developer explicitly said the final push is not a release.

Work already started in the shared checkout:

- Baseline `go vet ./...` and `go test ./...` passed before edits.
- `go.mod` and Go import paths now use `github.com/ygorPaulo074/layer-oriented-architecture`.
- `internal/meta` now has linker-set build metadata and a `debug.ReadBuildInfo` fallback; the CLI recognizes `--version` and formats version, commit and build date. Tests for metadata and the flag have been added. These changes are not yet verified.
- Tests for `arch-lod init` in the current directory and confirmation in a non-empty directory have been added; the confirmation behavior is not implemented yet.
- Copilot CLI 1.0.129 completed the README-only task successfully. Review the README asset names against the GoReleaser configuration before considering that work done; Copilot assumed the current `scripts/release.sh` names.
- The Pages workflow was made release-driven for the separate version-history request. It creates `pages/<release-tag>` from the release commit and archives those snapshots. The page still needs the visible version and history selector, and the workflow needs validation against that markup.
- The page background was darkened by about 15% at the developer's request.

Historical distribution checklist (superseded by the current status below):

1. Add `.goreleaser.yaml` for Linux, macOS and Windows on amd64 and arm64, with CGO disabled, tar.gz/Windows zip archives and SHA-256 `checksums.txt`; run `goreleaser check` if the tool is available.
2. Add `.github/workflows/release.yml` on `v*` tags with `contents: write`. Keep the existing verification workflow unchanged. The Pages workflow must create its `pages/<tag>` branch from that release tag, never from `main`.
3. Add HTTPS-only `scripts/install.sh` and `scripts/install.ps1`; support latest or `VERSION`, verify the matching SHA-256, install in the user's bin directory, update the Windows user's PATH, and warn when the install directory is not on PATH.
4. Finish `init` with no directory argument: initialize the current directory using its folder name and ask before writing into a non-empty directory. Preserve `init <name>` and keep the new tests.
5. Review and correct the Copilot-edited README against the final archive/checksum names. Document both installers, manual release installation, `go install ...@latest`, the requested quick start, and source builds under Contributing.
6. Add the short distribution section to `ARCHITECTURE.md`, update `docs/architecture-comparison.md` if needed, record the decision in `docs/decisions.md`, and add the required changelog entry.
7. Add a prominent release version and previous-release selector to `site/index.html`. Build the version archive from published releases; each production release gets its own `pages/<tag>` snapshot branch based on that release.
8. Run the required checks after changes. Record anything unavailable or not validated. Then create small commits and push to the existing remote branch; do not create a tag or release.

### Current status of the distribution request (2026-12-18)

The GoReleaser configuration and tag-triggered release workflow, HTTPS installer scripts, version metadata, current-directory `init` confirmation, release README instructions, architecture note, decision, progress entry and changelog are implemented. The generated wrapper also supports GoReleaser archives while retaining its legacy asset fallback. `go vet ./...`, `go test ./...` and `goreleaser check` passed. No tag or release has been created. The implementation is committed locally; no push was made.

The release-version/history selector described in item 7 above belongs to the separate Pages history work and is not included in the distribution request; it remains incomplete.

### Plan for Claude's continuation

1. Preserve the existing worktree. Commits `bbbb7a2` and `832170d` are local and not pushed. Pre-existing worktree changes remain in `CLAUDE.md`, `site/index.html`, deleted `.github/workflows/pages.yml` and `.github/workflows/test.yml`, and untracked `.github/workflows/publish-docs.yml` and `.github/workflows/verify.yml`; inspect and retain them rather than cleaning or overwriting them.
2. Finish the separate Pages history task: add the current release version and previous-release selector to `site/index.html`, then statically validate that `.github/workflows/publish-docs.yml` builds each `pages/<tag>` snapshot from that release tag. Do not create a tag or release.
3. Keep release delivery validation pending until a release is authorized and published. Go tests, `go vet`, and `goreleaser check` already pass; actual GitHub downloads and workflow execution have not been verified. A GoReleaser snapshot build was not run because `dist/` already contains files.
4. Continue the architecture gaps in the order below: align the remaining formats, implement trail integrity, enforce agent conformance, complete the missing commands and behaviors, then review the full specification comparison. Treat `ARCHITECTURE.md` as the source of truth, write in English, add tests first, append decisions/progress/changelog entries, and never weaken existing tests.

### 1. Finish the formats (first, because the rest builds on them)
1. Rules with `executable {form, ref}` and `unverified` health (§6.1).
2. `profiles` replacing `environments`, changing runtime behavior only (§7.3, T10).
3. Decision and proposal records as in Appendix B.
4. The `trail` and `windows` settings of Appendix A (together with step 2).

This step is finished when the Appendix A `blueprint.json` passes `check`, ideally as a conformance case.

### 2. Trail integrity (§12.1; T02, T03)
Hash chain, Appendix B record shape, checkpoints in `lock.json`, mandatory verification in phase 0. Finished when editing, deleting or reordering a record makes the build fail at any reaction level.

### 3. Agent conformance (§11; T04, T05, T06)
Areas, `propose_only`, versions changed by agents, weakened tests, lock hash in the changelog, attempt ceiling. Finished when each enforced policy of §11.1 has a check and a test.

### 4. Missing commands and behaviors
- `consult` (T14) and `package` with `version.json` (T15); a draft is on the local branch mentioned above.
- The trail recording module in `trail/module/` (§12.1, §14).
- Database and collector destinations (T11).
- Repository model question (T13), which only makes sense with `workspace.json` support (§5.1).

### 5. Release
1. Review `ARCHITECTURE.md` section by section against the tool; `architecture-comparison.md` came from reading code and schemas, not from a full audit.
2. CI green on all systems (the developer checks it).
3. `scripts/release.sh`, then a GitHub release `v<version>` with the binaries and `SHA256SUMS`. Publishing is outward-facing: the developer decides when.
4. Check that the wrapper downloads that release on Windows, Linux and macOS, which has never run against GitHub.
5. Update `README.md`, `progress.md` and the status shown in `site/`.

### Worth confirming with the developer along the way
- Whether the semantic verdict cache should survive a fresh checkout, now that trail data is not committed.
- The record format for anything the specification does not describe.
- What stays experimental in the first release (semantic phase, OpenFastTrace output, visual rules).
