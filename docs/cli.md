# Commands

`arch-lod <command> [dir]`; without `dir`, the current folder. `arch-lod --help` prints the syntax. Most commands accept `--json`.

Exit codes: `0` success, `1` invalid project, rejection or failure, `2` wrong usage. With the default reaction level a `build` with findings still exits 0.

## Project

| Command | What it does | Options |
|---|---|---|
| `init` | creates a project, with a working example; run again, it changes nothing | `--yes` accepts the defaults |
| `detect` | lists the languages and infrastructure found | |
| `check` | validates files against schemas, references, markers and boundaries | |
| `trace` | shows the code and tests linked to each rule: linked, orphan, outdated, unlinked | `--oft` exports for OpenFastTrace |
| `build` | runs the phases state, structural, weight, executable, mutation and, if enabled, semantic and report | `--env`, `--agent` for the trail record |
| `package` | assembles `dist/` with only what goes to production and tests it; never deploys | |

## Generated documents

| Command | What it does | Options |
|---|---|---|
| `specs` | writes `SPECS.md` for each unit | |
| `digest` | writes `DIGEST.md`, the summary of the project and its trail | |
| `report` | writes the HTML report | `--out` |
| `test generate` | writes neutral scenarios from event catalogs and data schemas | |

## Governance

| Command | What it does | Options |
|---|---|---|
| `rule new` | adds a rule to a unit | `--text`, `--criticality`, `--visibility`, `--reason`, `--form`, `--ref` |
| `rule revise` | records a new revision of a changed rule | `--editorial --reason --by` when the meaning did not change |
| `rule review` | records a human review; refused to an agent | `--by`, `--reason`, `--env` |
| `proposal new` | opens a proposal | `--data` with JSON |
| `proposal list` | lists proposals | |
| `proposal apply`, `proposal reject` | decides a proposal | `--by`, `--reason` |
| `decision list` | lists decisions | |
| `decision ack`, `decision communicated` | marks a decision as seen or communicated | |
| `decision revert` | reverts a decision with a new record | `--by`, `--reason` |
| `approve` | approves the current state of a unit | `--by`, `--reason` |

## Agents and trail

| Command | What it does | Options |
|---|---|---|
| `verify` | compares a change of an agent with a base: its types and units, proposals, versions, weakened tests, trail, changelog | `--base`, `--agent` |
| `consult` | returns the public surface of a unit and records the use | `--env`, `--agent` |
| `log` | appends a record to the trail | `--type`, `--source`, `--env`, `--agent`, `--class`, `--corrects`, `--data` |
| `trail summarize` | writes the summaries of the trail | |
| `changelog add` | appends to the changelog of an agent | `--agent`, `--data` |
| `diary add` | appends to the diary of an agent | `--agent`, `--text` |

## Versions and distribution

| Command | What it does | Options |
|---|---|---|
| `classify` | suggests the version change of each unit | |
| `lock` | writes `lock.json`, with the checkpoints of the trail | |
| `vendor` | keeps the binary inside the project, for use without downloads | |
| `upgrade` | changes the pinned version, renews the wrapper and, past 0.1.0, replaces the default `areas` of agents by `types`, naming the agents it cannot convert | `--to` |
| `version` | shows version, commit and date | |

## Local tools

| Command | What it does | Options |
|---|---|---|
| `ui` | configuration page on this computer | `--port` |
| `mcp` | MCP server on standard input and output | |
| `mcp config` | prints the configuration for an MCP client; writes nothing | `--client` name or `all` |

## Environment variables

| Variable | Use |
|---|---|
| `ARCH_LOD_AGENT` | agent identity when `--agent` is absent |
| `ARCH_LOD_ORCHESTRATOR` | any value marks a changelog entry as recorded by an orchestrator |
| `ARCH_LOD_RELEASES_URL` | where `init` reads the published versions; `off` keeps it offline |
| `ARCH_LOD_HOME` | cache folder of the wrapper |
| `ARCH_LOD_DOWNLOAD_BASE` | where the wrapper downloads from, for a mirror |
| `ARCH_LOD_BIN` | binary tested by the conformance suite |
| `VERSION` | version for the install scripts, such as `v0.1.0` |

Only `init`, the wrapper and the install scripts use the network, apart from the AI of the optional semantic phase and what the tests of the project do.
