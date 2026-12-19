# Changelog

Only versions with releases in [VERSION](VERSION) are published.

## 0.1.2 (2026-12-19)

- Agents are assigned by `types` of work and `units` instead of paths, and cannot change their own assignment (#30). `areas` is still accepted; `upgrade` converts the default ones.
- `adapter` in the blueprint serves every engine without its own.
- The `language` of an engine is not required anymore.
- The specification describes the new layout, which the tool does not read yet (#29).

## 0.1.1 (2026-12-19)

- Versioning by issue, snapshot and release, documented in `docs/versioning.md` and checked on every pull request (#31).
- `init` and `upgrade` pin the newest published version by default, never one that was not released.

## 0.1.0 (2026-12-18)

First release, for Windows, Linux and macOS on amd64 and arm64.

- One GitHub release per operating system, tagged `<os>-v<version>`.
- `verify` checks a change of an agent against its areas, propose-only paths, versions, tests, trail, changelog and attempt ceiling.
- `consult`, `package` and `rule review`; recording module for Node in `trail/module/`; repository model question with `workspace.json`.
- `build` warns about rules without markers; `trace` calls them `unlinked`.
- Trail records carry a hash chain with checkpoints in `lock.json`; a broken chain always blocks.
- Incompatible formats: rules use `executable {form, ref}`, `profiles` replaces `environments`, decisions and proposals follow Appendix B, `trail` and `windows` follow Appendix A.
- Add versioned cross-platform release archives with SHA-256 checksums and verified user-local installers.
- Add `arch-lod --version` build metadata and current-directory initialization with confirmation for non-empty folders.
