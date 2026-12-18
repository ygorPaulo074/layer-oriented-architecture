# Agent tasks

Work needed to close the gaps with `ARCHITECTURE.md` (groups 2 to 5). Section and line numbers refer to the specification of 2026-12-18.

## Rules for every task

- Read `CLAUDE.md` and the cited section first. The specification wins over the current code.
- Tests first. Add a conformance case when the behavior is visible. Do not weaken a test.
- Record decisions in `docs/decisions.md` and progress in `docs/progress.md`, including what was not verified.
- Done means: `go vet ./... && go test ./...` passes and the CI is green.
- **Group 1 (file formats) is under review by the developer.** Do not change a format listed in `architecture-comparison.md` on your own. A task marked *needs format decision* waits for it.

## Group 2: trail integrity (§12.1, lines 595–620)

### T01. Keep trail data out of git
- Spec: §5.4 (line 263), §12.1 (line 614), §16.6 (lines 782–790).
- Do: add the trail data folders to the `.gitignore` written by `init` (`internal/initw`). `trail/agents/` and `trail/module/` stay versioned. Honor a custom trail folder.
- Note: the semantic verdict cache lives in the trail; check that nothing expects it in git.
- Depends on: nothing.

### T02. Hash chain
- Spec: §12 (lines 581–593), §12.1 mechanisms 1 and 2 (lines 599–600), Appendix B (line 924).
- Do: each record stores `prev` and `hash`, per trail file, safe under concurrent writers, including separate processes. Editing, deleting or reordering a record must be detectable. Code: `internal/logline`.
- Depends on: nothing. *Needs format decision* for the rest of the record layout; add only `prev` and `hash` until then.

### T03. Checkpoints and mandatory verification
- Spec: §12.1 mechanisms 3 and 4 (lines 601–602), §7.1 phase 0 (lines 316–330), §7.4 (trail integrity always blocks).
- Do: `lock` writes the head hash of each trail file to `lock.json`; phase 0 verifies chains and checkpoints. A break always blocks, ignoring reaction levels and `disabled_phases`. A missing file is `unavailable` and blocks only on the authoritative destination. A change to `trail/**` under an agent identity is rejected.
- Also: the report states, per destination, whether there is prevention or only detection, and the last verified checkpoint (lines 604–618).
- Depends on: T02.

## Group 3: agent conformance (§11, lines 523–579)

### T04. Verifier of changed files
- Spec: §11.3 (lines 563–567), §11.1 policies 2, 5, 6 (lines 525–541), §11.2 (lines 543–561).
- Do: compare each change (git diff) with the agent's `areas`; report changes outside them, version fields changed by an agent and generated files written by an agent. In `block` mode read configuration, rulebook and scripts from the base version, and take the identity from the platform. In `record` and `warn` the report states those conditions.
- Part that *needs format decision*: `propose_only` (not accepted by the schema today).
- Depends on: nothing.

### T05. Anti-weakening
- Spec: §11.1 policy 4, §11.3, §7.4 (lines 362–382).
- Do: run tests before and after the change; report a drop in assertions or coverage.
- Depends on: T04.

### T06. Lock hash, changelog and attempt ceiling
- Spec: §11.1 policies 1, 7 and 9; §11.2 (changelog, diary, failure signature).
- Do: the changelog records the lock hash at start and end; the build compares it with the current lock, reports a task without a changelog entry and an agent above its attempt ceiling. Policies with a check become `enforced` and follow the reaction level.
- Depends on: T04.

## Group 4: missing behaviors

### T07. External acknowledgment
- Spec: §13.1 (lines 624–628). A unit depending on an external with `verified_against_real: never` requires explicit acknowledgment by the developer, recorded.

### T08. `conflicting` health
- Spec: §6.3 (lines 306–312). The specification does not define when a unit is conflicting: propose a definition to the developer before coding.

### T09. Split and merge suggestions
- Spec: §7.2 (lines 332–348). Above a limit: suggestion. Above limit × `extreme_factor`: violation.
- *Needs format decision* (`extreme` today).

### T10. Profiles
- Spec: §7.3 (lines 350–360). Profiles change runtime behavior only (trail detail, windows, satellites) and never phases, rules, limits or levels.

### T11. Database and collector destinations
- Spec: §12 (line 590), §12.1 prevention table (lines 604–612). Credentials only by environment reference. Insert-only on the database.

### T12. DIGEST changes since the previous period
- Spec: §12 (line 592). Output must stay deterministic: define the period from the data, not the clock.

### T13. Repository model question
- Spec: §16.4 (line 766), §5.1 (lines 183–195). Ask it in `init`, default single.

## Group 5: missing commands

### T14. `consult`
- Spec: §5.4 (line 262), §11.2 (line 560). Derived views, such as the public surface of a neighbor; each use is logged. Offer it over MCP too.

### T15. `package` and `version.json`
- Spec: §14 (lines 664–678). Allowlist; tests run against the assembled package; engines marked as not shipped and the example stay out. Includes the trail recording module (`trail/module/`), which does not exist yet and may be split into its own task.
- Never deploys (§15.3).

### T16. `mcp config --client`
- Spec: §13.4 (lines 652–662). Print the configuration for one client or `all`. Never change a client's configuration without confirmation.

## Suggested order

T01, T02, T03, T04, T05, T06, then the others independently.
