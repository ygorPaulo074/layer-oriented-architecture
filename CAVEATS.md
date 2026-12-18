# Caveats

Details in `docs/progress.md`, `docs/decisions.md` and, against the specification, `docs/architecture-comparison.md`.

## Know before using

1. With the default `record`, the build exits 0 even with a broken contract or a failing test. Set `block` to reject.
2. `build`, `report` and `mcp` run commands declared by the repository. Use them only on repositories you trust.
3. No release has been published. The wrapper can only download after `scripts/release.sh` is run and the files are attached to a release. Binaries are not signed.

## Decisions taken without you

- Manifest format, command names and codes are inventions of the implementation. Changing them after there are users is costly.
- `--by` and agent identity are declared text. `approve` is not offered over MCP, but an agent with a terminal can call it.

## History integrity

- Nothing prevents or detects direct editing of trail, decision or changelog files.
- `build` writes to the trail, which produces git changes on every run.
- Only the folder destination exists; performance records do not expire.

## Limits of what is verified

- Every rule-to-code link is weak. The boundary check only looks at `uses`.
- No weight report without declared limits; `conflicting` health is never set.
- Data migration plans, externals acknowledgment, agent areas, weakened tests and the attempt ceiling are not checked.
- `mutant_survived`, the semantic phase, `mcp` and `ui` have no conformance case.

## Semantic phase (experimental)

- Run once against the real AI (Claude Code client, on Windows): a correct invariant was `consistent` and a deliberately broken one was reported. Two calls say nothing about verdict quality in general.
- No adapter for `env`, `keychain` or `local`.

## Left out

- `workspace.json`, several instances, repository model question, database type detection.
- `adopt`, AI satellites.

## Your environment

- Go 1.27.5 was installed (winget).
- All Docker containers on Ubuntu were removed at your request, including `clebim-postgres`; volumes remain (`docker compose up -d` in the sistema-v0.1 folder).
- The images `eclipse-temurin:17-jre` and `node:24-alpine` are still downloaded.
