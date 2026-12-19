# Layer Oriented Development

`arch-lod` is the reference command-line tool for Layer Oriented Development: it creates, verifies and documents repositories organized in layers (intent, domain, node, engine). The architecture is specified in [ARCHITECTURE.md](ARCHITECTURE.md).

> **Status: early.** Formats may still change, and a few items of the specification are not implemented (see [the comparison](docs/architecture-comparison.md)).

## Install

### Installer scripts

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/ygorPaulo074/layer-oriented-architecture/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/ygorPaulo074/layer-oriented-architecture/main/scripts/install.ps1 | iex
```

Both scripts install the latest release by default. Set `VERSION` to a tag such as `v1.2.3` to install a specific release.

### GitHub Releases

Download the archive for your operating system and architecture, plus `checksums.txt`, from [GitHub Releases](https://github.com/ygorPaulo074/layer-oriented-architecture/releases). Archives are named `arch-lod_<version>_<os>_<arch>.tar.gz` (Linux and macOS) or `.zip` (Windows). Extract the archive and place `arch-lod` (or `arch-lod.exe`) in a directory on `PATH`.

Before extracting, verify the archive's SHA-256 against its entry in `checksums.txt`.

### Go

Go 1.27 or newer:

```sh
go install github.com/ygorPaulo074/layer-oriented-architecture/cmd/arch-lod@latest
```

## Quick start

```sh
mkdir my-project && cd my-project && arch-lod init
arch-lod build
```

`arch-lod init` asks a few questions; use `--yes` to accept the defaults.
The generated example is in TypeScript. Its tests need Node 22.18+ and Redis (`docker compose up -d` in the engine folder, or `REDIS_URL`); without them they are reported as skipped.

## Commands

| Command | What it does |
|---|---|
| `init`, `detect` | create a project; detect languages and infrastructure |
| `check`, `trace` | validate the files; show which code is tagged for each rule |
| `build` | state, structure, weight, tests, mutation and, optionally, AI verification |
| `specs`, `digest`, `report` | generate documentation and the HTML report |
| `test generate` | create neutral test scenarios from catalogs and schemas |
| `log`, `trail summarize` | append-only logs |
| `rule`, `proposal`, `decision`, `approve` | governance; `rule review` records a human review |
| `verify --base <ref> --agent <id>` | check a change of an agent: areas, proposals, versions, weakened tests, trail |
| `consult <unit>` | public surface of a unit; the use is recorded |
| `package` | assemble `dist/` for production and test it; never deploys |
| `classify`, `lock`, `changelog`, `diary` | versioning and history |
| `vendor`, `upgrade` | distribution |
| `ui`, `mcp` | local configuration page; MCP server |

Run `arch-lod --help` for the full syntax.

## Reaction levels

Each check can `record` (default), `warn` or `block`, set in `reactions` of `blueprint.json` for the whole project or for a scope. With the default, the build lists problems and exits 0; only `block` rejects.

## Generated files

| File | Default place | With `build.output` |
|---|---|---|
| `SPECS.md` | each unit folder | `<output>/specs/<unit>/` |
| `DIGEST.md` | `trail/` | `<output>/` |
| HTML report | `dist/report.html` | `<output>/report.html` |

Logs stay in `trail/`, outside git, in hash-chained files: `lock` writes checkpoints to `lock.json` and `build` always rejects a tampered trail. Applications record through `trail/module/trail.mjs` (Node) or `arch-lod log`. Generated test scenarios stay in each node, under `tests/scenarios/`.

To generate at the end of every build, add to `blueprint.json`:

```json
"build": { "report": ["summarize", "specs", "digest", "html"], "output": "generated" }
```

Items run in the listed order. This phase never blocks.

## Verifying agents

Run `arch-lod verify --base main --agent <id>` in a pipeline the agent does not control, taking the id from the author of the pull request. Areas and reaction levels are read from the base version. By default violations are only recorded; set `reactions` to `block` to reject them.

## Security

`build`, `report` and `mcp` run commands declared by the repository (test adapters). Use them only on repositories you trust. The optional AI verification sends rule text, code and tests to the configured AI and may cost money; it is off by default.

## Contributing

Build from source (Go 1.27 or newer):

```sh
git clone https://github.com/ygorPaulo074/layer-oriented-architecture.git
cd layer-oriented-architecture
go build -o arch-lod ./cmd/arch-lod     # arch-lod.exe on Windows
```

Run the Go checks and tests:

```sh
go vet ./... && go test ./...
```

See [CLAUDE.md](CLAUDE.md) for the layout and rules, [conformance/](conformance/README.md) for the language-independent test suite, and [docs/](docs/) for decisions and progress.

## License

[MIT](LICENSE)
