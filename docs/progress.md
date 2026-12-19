# Progress

What was verified and what was not, as of 2026-12-19. What is missing is in [the comparison](architecture-comparison.md) and the [roadmap](roadmap.md).

## Verified

| What | Where |
|---|---|
| Go tests and conformance suite | CI on Linux, macOS and Windows, x86-64 and arm64 |
| Example with a real Redis, including a killed mutant | CI on Linux and macOS; Windows by hand |
| Release 0.1.0 of the three systems | all six archives downloaded from GitHub, checksums correct |
| Wrapper | download from GitHub with `sh` and PowerShell on Windows and `sh` on Linux; refused checksum and cache with a local server |
| `install.sh` | Linux, from GitHub |
| Semantic phase with a real AI | by hand on the example: a consistent rule, a reused verdict and a detected contradiction |
| OpenFastTrace 4.12.1 reads `trace --oft` | by hand: valid example, uncovered rule, and orphaned, outdated and predated links |

OpenFastTrace counts a tag in dead code as coverage; the `weak` strength and a wrong engine header only show in `arch-lod`.

## Not verified

- The release checks added in 0.1.1 (tag on `release`, releases listed in `VERSION`) in a real release, and closing an issue by a merge into a snapshot.
- `install.ps1` from start to end, and installation on macOS.
- `init` questions typed in a real terminal.
- `mcp` with a real client.
- Trail records written by several processes at the same time.
- How much context `SPECS.md` saves an agent.
