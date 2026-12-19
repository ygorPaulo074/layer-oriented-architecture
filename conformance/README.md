# Conformance suite

Each folder in `cases/` is a case independent of the implementation language:

| File | Content |
|---|---|
| `repo/` | example instance (the command runs inside it); optional, absent means an empty folder |
| `case.json` | `args`, expected `exit_code`, `setup` commands run first, `files` that must exist and `absent` files that must not, `volatile` |
| `overlay/` | files replaced after `setup`, to simulate a change |
| `expected.json` | keys of the JSON output that must be equal |

Every case runs on a copy. The `message` field of diagnostics is ignored. Order is `path`, `code`, `unit`. `volatile: true` skips comparing two runs (ids and times).

Run against this implementation with `go test ./...`, or against another with `ARCH_LOD_BIN` set to its binary. The suite sets `ARCH_LOD_RELEASES_URL=off`, so `init` does not use the network.

## Diagnostic codes

| Code | When |
|---|---|
| `blueprint_missing` | no `blueprint.json` |
| `file_unreadable` | a file or folder could not be read |
| `json_invalid` | malformed JSON |
| `schema_invalid` | does not match the schema |
| `marker_invalid` | marker regex does not compile or lacks a named group |
| `manifest_missing`, `manifest_misplaced` | unit folder without manifest; manifest where no such unit belongs |
| `id_kind_mismatch`, `id_duplicate`, `rule_id_duplicate` | id problems |
| `reference_unknown`, `reference_kind_invalid`, `member_outside`, `dependency_cycle` | reference problems |
| `state_id_mismatch`, `state_version_mismatch` | `state.json` of another unit or version |
| `tag_orphan`, `tag_rev_mismatch`, `header_mismatch` | marker problems |
| `boundary_violation`, `satellite_undeclared` | core depends on a satellite; satellite without manifest (warning) |
| `catalog_no_initial`, `catalog_pair_undeclared`, `catalog_state_unreachable`, `catalog_dead_end` | event catalog |
| `lock_outdated`, `lock_unknown_unit` | lock against manifests |
| `weight_rules_per_node`, `weight_nodes_per_domain`, `weight_fan_in`, `weight_fan_out` | above limit x `extreme_factor` (above a limit alone is the warning `weight_suggestion`) |
| `external_unacknowledged` | a unit uses an external `never` verified, without acknowledgment |
| `test_failed`, `adapter_error` | execution |
| `event_untested`, `scenarios_outdated` | scenarios |
| `rule_rev_stale`, `version_bump_insufficient`, `compat_expired` | versioning |
| `decision_missing`, `decision_uncommunicated` | governance |
| `mutant_survived`, `mutation_missing` | mutation |
| `trail_broken`, `trail_missing` | trail chain or checkpoint; always `block` (`trail_unavailable` is only a warning) |
| `rule_unverified`, `rule_pending_review` | warnings: rule without executable form, or waiting for a person |
| `rule_unlinked` | warning: rule without a marker in the code |
| `semantic_inconsistent`, `semantic_unclear`, `semantic_skipped`, `semantic_privacy`, `semantic_variable_missing` | optional AI verification |
| `agent_undeclared`, `outside_area`, `proposal_required`, `version_changed`, `test_weakened`, `changelog_missing`, `lock_hash_stale`, `attempt_ceiling` | `verify`: change of an agent; each follows its policy in `policies.json` |
| `trail_modified`, `history_rewritten` | `verify`: history changed; always `block` |
| `test_baseline_unavailable` | `verify`, warning: the tests of the base version did not run |

Each build finding carries `phase` and `level`; the build exits 1 only when a finding is `block`.

## Adapter protocol (version 1)

The command in `adapter` of the engine manifest, or of the blueprint for engines without one, runs in the engine folder. It reads one line on standard input and writes one JSON.

- `{"protocol":1,"action":"test","unit":"engine.x"}` → `{"protocol":1,"skipped":"optional reason","tests":[{"id":"...","status":"passed|failed|skipped","reason":"..."}]}`
- `{"protocol":1,"action":"mutate","unit":"engine.x","rules":[{"id":"r","locations":[{"file":"src/a","line":3}]}]}` → `{"protocol":1,"mutants":[{"rule":"r","id":"...","status":"killed|survived|skipped"}]}`

## Trail chain

Each line of `<trail>/<env>/<unit>/<date>/<type>.jsonl` carries `prev` (the `hash` of the previous line, empty in the first) and `hash`: SHA-256, in hexadecimal, of the record without `hash`, written as compact JSON with keys sorted, numbers as they were read and `<`, `>`, `&` escaped as `\u003c`, `\u003e`, `\u0026`. `lock.json` keeps in `checkpoints` the last hash of each audit file.

## Report phase

`build.report` in the blueprint lists what `build` generates at the end, in order: `summarize`, `specs`, `digest`, `html`. `build.output` is the folder that receives the files (`specs/<unit>/SPECS.md`, `DIGEST.md`, `report.html`). The phase `report` only appears when requested and never blocks: `report_failed` and `report_kept` are warnings.
