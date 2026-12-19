# Progress

All entries are of 2026-12-18. Decisions are in `decisions.md`.

| Stage | Done | Not verified or not done |
|---|---|---|
| M0 schemas and reading | schemas, `check`, derived graph | `workspace.json` schema |
| M1 `init` | wizard, example, `detect` | wizard typed in a real terminal |
| M2 tags and structure | scanner, catalog and boundary checks, specobject export | imports in code are not analyzed |
| M3 build | phases state to executable, reaction levels, adapter protocol | coverage adapter |
| M4 generators | `specs`, `digest`, `test generate` | token gain of SPECS.md |
| M5 trail | append-only records, windows, summaries | database and collector, expiry, multi-process writes |
| M6 versioning | `classify`, `lock`, `rule revise` | data migration plan, git release tags |
| M7 governance | rules, proposals, decisions, approval, changelog, diary | diff verification, attempt ceiling |
| M8 mutation and report | mutation phase, HTML report | example adapter does four swaps only |
| M9 distribution | wrapper, `vendor`, `upgrade`, release script | no release published |
| M10 tooling | `ui`, `mcp` | real MCP client; `ui` in a browser |
| Phase 5 semantic (experimental) | phase, budget, cache, `init` question, Claude Code adapter | adapters for `env`, `keychain`, `local` |

## Alignment with the specification

Done: layers `author`/`approval`; numeric revisions; `reactions`; `extreme_factor`; `tooling`, `proposals`, `propose_only` (accepted, not enforced), `arch_version`; trail data ignored by git; `mcp config`; DIGEST changes; `acknowledged_externals`; report phase with `build.output`.

## Verification so far

- Real semantic adapter on the example (model claude-sonnet-5-5): first verdict `consistent`, cost 0.020; the second build made no new call; a `reset` changed to return -1 was reported as `semantic_inconsistent`.

- Example with build against a real Redis on Windows and Linux; the mutant is killed, and a weakened test produces `mutant_survived`.
- Wrapper download from a local server, wrong checksum refused, cache reused.
- GitHub Actions (commit fe73bb6):

| Machine | Tests and conformance | Example with Redis |
|---|---|---|
| Linux x86-64 and arm64 | passed | passed |
| macOS arm64 | passed | passed |
| macOS Intel | passed | cancelled |
| Windows x86-64 and arm64 | passed | skipped (no Redis) |

Defect found there and fixed: on Windows arm64 the `sh` wrapper asked for the x86-64 binary.

## Distribution update (2026-12-18)

GoReleaser configuration and a tag-triggered release workflow now build Linux, macOS and Windows binaries for amd64 and arm64. HTTPS-only install scripts verify each release archive's SHA-256 before installing in the user's bin directory. The CLI reports its version, commit and build date; `init` without a directory uses the current folder and confirms before changing a non-empty folder. The README and architecture specification describe the release installation flow.

Not verified here: a published release or actual downloads from GitHub. `goreleaser check` remains pending if GoReleaser is unavailable. The release workflow itself is not run because no tag or release is being created.

Verification update (superseding the pending-tool note above): `go vet ./...`, `go test ./...` and `goreleaser check` passed. Shell and PowerShell installer scripts parsed successfully, and wrapper tests cover both legacy assets and GoReleaser archives. Published-release downloads and the release workflow remain unverified because no tag or release was created.

## Formats and trail integrity (2026-12-18)

Rule forms, profiles, decision and proposal records, trail and window settings, and the trail hash chain with checkpoints. Verified on Windows with tests, a conformance case and a tampered trail by hand. Not verified: Linux and macOS for these changes (CI), appends from several processes at once (only goroutines), and a real release.

## Ready for a first release (2026-12-18)

Agent conformance, `consult`, `package`, human reviews, the recording module and the repository model question are implemented (D95 to D102).

Verified: `go vet` and all tests on Windows x86-64; the test binaries on Linux x86-64 (WSL, without Node and Redis, short mode). GoReleaser built the six archives in a throwaway clone with a local `v0.1.0` tag; served from a local address, the wrappers (`sh` and PowerShell on Windows, `sh` on Linux) and a copy of `install.sh` downloaded, checked and ran them.

Not verified: macOS, arm64 and the example with Redis after these changes (CI); `install.ps1` end to end, since it changes the PATH of the user; GitHub downloads, the release workflow and the publication of the documentation, which need a real tag.
