# Layer Oriented Development

`arch-lod` is the reference command-line tool for Layer Oriented Development: it creates, verifies and documents repositories organized in layers (intent, domain, node, engine). The architecture is specified in [ARCHITECTURE.md](ARCHITECTURE.md).

> **Status: early.** The tool does not yet conform to the whole specification (see [the comparison](docs/architecture-comparison.md)) and formats may change.

## Install

Build from source (Go 1.27 or newer):

```
git clone https://github.com/ygorPaulo074/layer-oriented-architecture.git
cd layer-oriented-architecture
go build -o arch-lod ./cmd/arch-lod     # arch-lod.exe on Windows
```

## Quick start

```
arch-lod init my-project        # asks a few questions; --yes accepts the defaults
arch-lod build my-project
```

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
| `rule`, `proposal`, `decision`, `approve` | governance |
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

Logs stay in `trail/`. Generated test scenarios stay in each node, under `tests/scenarios/`.

To generate at the end of every build, add to `blueprint.json`:

```json
"build": { "report": ["summarize", "specs", "digest", "html"], "output": "generated" }
```

Items run in the listed order. This phase never blocks.

## Security

`build`, `report` and `mcp` run commands declared by the repository (test adapters). Use them only on repositories you trust. The optional AI verification sends rule text, code and tests to the configured AI and may cost money; it is off by default.

## Contributing

```
go vet ./... && go test ./...
```

See [CLAUDE.md](CLAUDE.md) for the layout and rules, [conformance/](conformance/README.md) for the language-independent test suite, and [docs/](docs/) for decisions and progress.

## License

[MIT](LICENSE)
