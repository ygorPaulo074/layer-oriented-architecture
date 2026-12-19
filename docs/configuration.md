# Configuration

`blueprint.json` at the root of the project configures everything. `init` writes it and [the schema](../schemas/blueprint.schema.json) validates it. The last column says what has no effect yet, with its issue.

## Required

| Field | Use |
|---|---|
| `schema_version` | always `1` |
| `name` | name of the project |
| `tool_version` | version the wrapper downloads |
| `layers` | the four layers with `author` (`human`, `ai`, `any`) and `approval` (`none`, `proposal`, `human`); they describe the normal flow and are not enforced |
| `markers` | regular expressions that find `rule`, `infra` and `file_header` markers in the code |

## Verification

| Field | Use | Not in effect |
|---|---|---|
| `reactions` | `default` is `record`, `warn` or `block`; `overrides` sets a `level` for a path pattern in `scope`, and the most specific pattern wins | `warn` is not highlighted in the digest ([#4](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/4)) |
| `limits` | `rules_per_node`, `nodes_per_domain`, `fan_in`, `fan_out`; above a limit is a suggestion, above limit x `extreme_factor` is a finding | |
| `build` | `fail_fast` (default true), `disabled_phases`, `test_timeout_seconds` (default 120), `report` and `output` for generated files | |
| `adapter` | command that runs the tests of every engine without its own `adapter`; files in it are relative to the project | |
| `semantic` | AI verification, off by default: `enabled`, `adapter`, `connection`, `scope` (default: `invariant` rules), `budget` | only the `client` connection has a ready adapter ([#12](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/12)) |
| `acknowledged_externals` | externals the developer accepts without verification against the real service | |

A broken trail chain always blocks, whatever the levels.

```json
"reactions": {
  "default": "record",
  "overrides": [{ "scope": "core/domain/billing/**", "level": "block" }]
}
```

## Agents and governance

| Field | Use | Not in effect |
|---|---|---|
| `agents` | `id`; `types` of work it changes directly (`intent`, `domain`, `flow`, `node`, `engine`, `test`, `external`, `satellite`, `configuration`); `propose_only` types that need an approved proposal; `units` where it works, with everything they contain (default: all); checked by `verify`. Path patterns in `areas` (0.1.0) are still accepted, without `types` | |
| `attempts` | number of equal build failures in a row at which `verify` reports the agent; absent means no ceiling | |
| `proposals` | `approver` (`master` or `dev`), `report_to_dev` | both ([#6](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/6)) |
| `tooling` | `mcp`, `ui`, `audit_report` | all ([#5](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/5)) |

## Trail and execution

| Field | Use | Not in effect |
|---|---|---|
| `trail` | `destinations` and `classes`; a destination has `type`, `path`, `authoritative` | types `database` and `collector` ([#9](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/9)); `rotation`, `classes` ([#10](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/10)); agent files ignore another folder ([#2](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/2)) |
| `profiles` | per environment: `trail_detail` (`full` or `audit`, which masks values), `windows`, `satellites`; read by the recording module | |
| `windows` | measurement windows: `duration`, `interval`, `collect`, `trigger` | only the first is used, and `collect` is ignored ([#10](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/10)) |
| `deployables` | `id`, `engines`, `artifact`, `target`, `depends_on`; the tool never deploys | |

## Informative

| Field | Use |
|---|---|
| `subjects` | areas chosen in `init` |
| `arch_version` | version of the specification |

Credentials are never written here: a connection refers to an environment variable.
