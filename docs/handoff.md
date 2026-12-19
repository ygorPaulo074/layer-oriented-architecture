# Handoff

Where `arch-lod` stands on 2026-12-18, after decision D102. Context, not orders.

## State

The steps planned here earlier (formats, trail integrity, agent conformance, missing commands) are done; [the comparison](architecture-comparison.md) lists what still differs from `ARCHITECTURE.md`. No tag or release exists.

## Releasing

Publishing is the decision of the developer. The steps:

1. The `Verify project` workflow must be green on `main` (the developer checks CI).
2. `VERSION` and `ToolVersion` in `internal/meta` hold the version; the release refuses a tag that differs. `git tag v0.1.0 && git push origin v0.1.0`. `release.yml` tests each system, publishes `linux-`, `darwin-` and `windows-v0.1.0` independently, and then starts `publish-docs.yml` on `main` with the tag.
3. Check the release files, run an installer and the wrapper against it, and open the site. `docs/progress.md` says what was rehearsed and what only a real release can show.

## Conventions

- The repository is in English; the developer writes in Portuguese.
- Tests first; decisions go to `docs/decisions.md`.
- `ARCH_LOD_RELEASES_URL=off` keeps `init` offline; `ARCH_LOD_BIN` runs the conformance suite against a binary.

## Ambiguities seen in the specification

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

## Open with the developer

- Semantic verdicts are cached in the trail, outside git: a fresh checkout asks the AI again, which may cost money.
