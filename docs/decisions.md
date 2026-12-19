# Decisions

Append-only log: to correct an entry, write a new one citing it. On 2026-12-18 the log was translated from Portuguese to English and condensed (D75).

## M0

- **D01** Tool name `arch-lod` (developer), constant `CommandName` in `internal/meta`.
- **D02** Command `check [dir] [--json]`: conformance needs a read-and-validate command. Discarded: internal tests only. Exit 0 valid, 1 invalid, 2 wrong usage.
- **D03** JSON keys in `snake_case`; every file has `schema_version`.
- **D04** Manifest fields: `id`, `kind`, `purpose`, `version`, `rules`, `catalog`, `uses`, `members`, `concern`, `language`, `shipped`, `verified_against_real`.
- **D05** `uses` is the source of dependencies and points only to `node`, `flow` or `external`. Containment comes from the folder.
- **D06** A missing `state.json` means `draft`. Discarded: requiring the file.
- **D07** `revision` is not written in the manifest.
- **D08** Four fixed layers; `governance` is free.
- **D09** Catalog checks postponed to M2.
- **D10** JSON Schema library `santhosh-tekuri/jsonschema/v6`. Discarded: our own.

## M1

- **D11** Minimal build (state and structural only) until M3.
- **D12** "Latest version" is the running binary; `init` uses no network. *(superseded by D76)*
- **D13** Running `init` again changes nothing; only `.gitignore` gets missing lines.
- **D14** `git init` only outside a repository; no commit.
- **D15** Repository model not asked: only single exists.
- **D16** `subjects` added to the blueprint schema.
- **D17** Policies start as guidance.
- **D18** Example scenarios hand-written until M4.
- **D19** Example Redis is a `docker-compose.yml`, not an external; own dependency-free client; Node 22.18 or newer.
- **D20** (developer) `rev` is a sequential number from 1; the text hash only detects change. Discarded: hash as `rev`.

## M2

- **D21** A rule without `rev` is at 1; a tag must cite the exact `rev`.
- **D22** Every link is `weak` until a coverage adapter exists.
- **D23** The scanner reads `core/` and `periphery/externals/`.
- **D24** "Unreachable" counts only allowed transitions; a dead end is a non-final state with no allowed transition.
- **D25** `trace [--json | --oft]`; `--oft` is experimental.
- **D26** The boundary is checked in `uses`, not in code imports.

## M3

- **D27** The build follows the levels; only `block` rejects, except an unreadable `blueprint.json`. Supersedes D11.
- **D28** `TestBrokenContractFails` contradicted the default level; replaced by `TestRecordIsTheDefaultAndNeverBlocks` and `TestBrokenBlueprintCannotPass`.
- **D29** Expectation of case `build-weight` fixed before entering the repository.
- **D30** `levels.areas`: last match wins.
- **D31** One extreme limit number, `block` by default; no weight check without `limits`.
- **D32** Fail-fast skips weight and execution after a block.
- **D33** Test adapter declared in the engine manifest; timeout 120 s.
- **D34** The build runs commands the repository declares.
- **D35** Profiles do not change the phases.

## M4

- **D36** Determinism is checked across two fresh copies.
- **D37** Commands `specs`, `digest`, `test generate`.
- **D38** Generated scenarios in `tests/scenarios/generated.json`; hand-edited files are kept.
- **D39** One scenario per transition and limit, plus data schema edges.
- **D40** A test is linked to an event through `covers`; only `build` demands it.
- **D41** Partial DIGEST.

## M5

- **D42** Commands `log` and `trail summarize`; the build records itself.
- **D43** Agent identity is self-declared and stamped `declared`, `undeclared` or `unknown`.
- **D44** Performance records in their own file.
- **D45** Windows of 5 min every 30 s; percentile by nearest rank.
- **D46** Nothing deletes the trail.
- **D47** Only the `folder` destination.
- **D48** No tamper detection (developer's choice at the time).

## M6

- **D49** `lock.json` keeps the picture of each unit.
- **D50** Commands `classify`, `lock`, `rule revise`.
- **D51** `rev` is raised by command; otherwise `rule_rev_stale`.
- **D52** Data schema change is major; new state, event or transition is major unless every consumer tolerates it.
- **D53** An editorial correction needs `--reason` and `--by`.
- **D54** Compatibility window `compat: [{version, until}]`.

## M7

- **D55** Commands `rule new`, `proposal`, `decision`, `approve`, `changelog add`, `diary add`.
- **D56** A proposal carries whole files and cannot write into history; the decision line comes first.
- **D57** `approve` produces a `baseline` decision.
- **D58** `--by` is free text.
- **D59** Reverting is a new decision; files are not restored.
- **D60** Changelog and diary in `trail/agents/<agent>/`.

## M8 to M10

- **D61** `mutation` phase, only on engines whose tests passed.
- **D62** `report` into `dist/report.html`; never blocks.
- **D63** Wrapper in three files, never overwritten.
- **D64** Download from GitHub releases with `SHA256SUMS`; cache outside the repository.
- **D65** The wrapper downloads only the pinned version.
- **D66** `vendor` copies the running binary for the current system.
- **D67** `upgrade` has no migrations: only `schema_version` 1 exists.
- **D68** `ui` is a validated text box on `127.0.0.1` with a token; saving records an `event`.
- **D69** `mcp` offers one tool per command; `init`, `approve`, `lock`, `vendor`, `upgrade`, `ui` and `--out` are left out.

## Semantic phase

- **D70** `ARCHITECTURE.md` is the source; section 7.4 now says a test that does not pass is reported as `failed`.
- **D71** Only `build` calls the AI; verdicts are cached in the trail.
- **D72** The budget is money; a call without a reported cost counts 1.
- **D73** `semantic.adapter` names the adapter command; only the `client` adapter ships.
- **D74** Without a valid verdict the phase is `skipped`.

## Language and source of truth

- **D75** (developer) The whole project is in English. Supersedes user messages in Portuguese. Test strings were translated with the messages they check; no check was removed. Earlier git history stays in Portuguese. `CLAUDE.md` and `GUIA_CLAUDE_CODE.md` only bootstrapped the project, will be discarded and were not translated.
- **D76** (developer) `init` uses the network to list the published versions (section 16.2); `ARCH_LOD_RELEASES_URL=off` disables it. Latest is preselected and used by `--yes`; without the list, the running version. Supersedes D12.
- **D77** (developer) The two bootstrap guides were deleted.
- **D78** (developer) `build.report` chains generation at the end of `build` (phase `report`, never blocks) and `build.output` sets a root for generated files, also used by `specs`, `digest` and `report`. Only the tool's own generators, not shell commands. The root is git-ignored and may not be a source or history folder.
- **D79** (developer) `CAVEATS.md` removed, `CLAUDE.md` rewritten for the current project, large Go files split, `site/` created for GitHub Pages (not published yet).
- **D80** (developer) Layers follow section 4.1: `author` and `approval` replace `governance`. They describe the normal flow and are not enforced. No migration: nothing was released.
- **D81** (developer) The gaps of groups 2 to 5 are written as agent tasks in `docs/agent-tasks.md`.
- **D82** (developer) A rule `revision` is a number, not a hash; `conflicting` health is removed. `ARCHITECTURE.md` sections 6.1, 6.3, 10.1 and Appendix B updated. Confirms D20 and supersedes D07 and the manifest name `rev`.
- **D83** (developer) Unit revisions in `lock.json` and `state.json` are numbers, raised when the contract picture changes; the manifest rule field is `revision`. Trail data is ignored by git, keeping `agents/` and `module/`.
- **D84** (developer) `reactions.default`/`overrides[scope]` (section 7.4) replace `levels`; the most specific scope wins (most literal characters; a tie goes to the last). There is no per-check level: the specification has none. `limits.extreme_factor` (section 7.2) replaces `extreme`: above a limit is a warning, above limit x factor follows the reaction level, no longer `block` by itself. Tests changed to match the specification. Supersedes D30 and D31.
- **D85** (developer) `tooling`, `proposals{approver, report_to_dev}`, `agents[].propose_only` and `arch_version` as in Appendix A; `mcp config --client` (section 13.4) only prints. `propose_only` and `report_to_dev` are accepted but not enforced yet.
- **D86** (developer) External acknowledgment (section 13.1) is a baseline decision on the external, made with `approve <external>`; until then `external_unacknowledged` follows the reaction level. The DIGEST compares the last two UTC days with records (section 12).
- **D87** The draft test of the DIGEST changes expected 5 records on the first day; the data has 4. The expectation was wrong and was corrected.
- **D88** (developer) The acknowledgment of an external is configuration: `acknowledged_externals` in `blueprint.json` (section 13.1 updated). Supersedes the `approve` form of D86.
- **D89** (developer) `init` writes `arch_version`. The unfinished agent drafts were committed to local branches and their worktrees removed.
- **D90** (developer) Publish cross-platform CLI archives from semantic version tags with SHA-256 checksums. Install scripts verify the archive before a user-local install; builds expose version, commit and date. `init` without a directory targets the current folder and confirms before writing into a non-empty folder.
- **D90** (developer) Rules declare `executable {form, ref}`, one or a list (section 6.1), replacing `verification`. A ref is relative to the unit or to a unit it contains. No form or missing ref: warning `rule_unverified` and the unit is not `verified`; `human_review` shows `rule_pending_review`. Recording a review in the trail is not implemented yet.
- **D91** (developer) `profiles` (section 7.3) replaces `environments`; `init` writes one per environment. Profiles never change the build; their runtime behavior belongs to the trail recording module, which does not exist yet.
- **D92** (developer) Decision and proposal records follow Appendix B: `outcome`, `ts`, ids `dec.NNNN` and `prop.NNNN`, approver `master-ai`. Supersedes the ids of D55.
- **D93** (developer) `trail.destinations`, `trail.classes` and `windows` follow Appendix A; database connections are only `env:NAME`. Only folder destinations are implemented; classes, rotation, retention and collection are accepted and not yet enforced. Only the first window is used. Ambiguity: Appendix A omits `schema_version` and `tool_version`; both stay required, because every file carries the first and the wrapper needs the second.
- **D94** (developer) Trail integrity (section 12.1): records use the Appendix B shape plus `agent`, `identity`, `corrects`, `data`, `prev`, `hash`; the hash is SHA-256 of the record as JSON with sorted keys, without `hash`. `lock` writes a checkpoint per audit file and keeps those of files absent from the checkout; performance files are chained but not checkpointed, since they may expire. `trail_broken` always blocks. Ambiguity: the spec does not say how a destination is declared authoritative, so `trail.destinations[].authoritative` was added; without it an absent file only warns. Rejection of `trail/**` changes made under an agent identity belongs to agent conformance and is not done yet.
- **D95** (developer) Conformance (section 11.3) is `verify --base <ref> --agent <id>`, separate from `build`, because it needs a change and an identity. Blueprint, policies and reactions come from the base commit. Proposing (a new open proposal) and the agent's own changelog and diary are always allowed; a file identical to an approved proposal is accepted, and the approval records themselves must be inside the areas. `trail_modified` and `history_rewritten` always block. Weakening is a removed file under `tests/` or a case that passed in the base and no longer runs; assertion counts are not inspected. The ceiling is the new optional `attempts` of the blueprint: consecutive failed builds with one signature. Identity is declared, not proven by the platform. No conformance case: the protocol cannot create the base commit.
- **D96** (developer) `consult <unit>` returns only the public surface and records each use in the trail (section 5.4). `package` (chapter 14) writes `dist/` from an allowlist: `src` of shipped engines, satellites with `shipped: true`, `trail/module` and `version.json` (units and lock hash). Engine tests run on a copy holding only the packaged sources; a failure publishes nothing, a skipped test does not block. Hidden files, links and installed dependencies stay out. A `dist/` the command did not write is never replaced.
- **D97** (developer) `trail/module/trail.mjs` is the recording module (section 5.3), for Node only and without dependencies; other languages follow the chain described in `conformance/README.md`. It shares the chain and the guard file with the command. `audit` detail masks every value of input and output except allowed keys, instead of needing a list of sensitive fields; an unknown environment is strict. `package` puts `profiles` in `version.json`, since the blueprint does not ship.
- **D98** (developer) `rule review <id> --by <who>` records a human review of that revision in the trail; it is refused under an agent identity. Because trail data is not versioned, a review is only seen where that trail exists.
- **D99** (developer) Rules without markers are `unlinked` in `trace` and a warning in `build` once the node has an engine.
- **D100** (developer) The wizard asks the repository model; `monorepo` adds the instance to `workspace.json` at the git root. No command acts on all instances yet, which section 5.1 leaves optional.
- **D101** (developer) Documentation is published by `publish-docs.yml` on `main` with the tag as input, because the `github-pages` environment refuses deployments from tags. `scripts/release.sh` was removed: GoReleaser replaces it.
- **D102** Two decisions were numbered D90; the one about archives and installers is the first, the one about rule forms the second. Neither line was rewritten.
- **D103** `docs/agent-tasks.md` (D81) was removed: its tasks are done or listed in `docs/architecture-comparison.md`.
- **D104** (developer) Each operating system has its own GitHub release: the tag `v<version>` starts three independent releases, `linux-v`, `darwin-v` and `windows-v`, each gated only by the tests of its system. Installers, wrapper and the version list of `init` look only at the releases of the current system. GoReleaser builds one system per run and the workflow creates the release, because GoReleaser requires a semantic tag. A team on mixed systems should pin a version published for all of them.
- **D105** (developer) `VERSION` at the root holds the tool version. A test compares it with `ToolVersion` in the code and the release workflow refuses a tag that differs. The page shows the installation per system and, from `versions.json`, which systems were released in each version.
- **D106** (developer) `docs/` gets an index and references for commands, configuration, releases and roadmap. A test fails when a command or blueprint field is undocumented or a relative link is broken. An archived page links to the documents of its own version. The open items of milestone `v0.1.0` move to `v0.1.1`.
- **D107** (developer) `docs/handoff.md` and `docs/validation.md` were removed and `docs/progress.md` now holds only the current state, not a history; git keeps the old text. What still applied moved to the comparison, releases and progress documents.
- **D108** (developer) `VERSION` lists every version with its date and its release per system, newest first, instead of holding only the current one (D105). The first line is the current version; a test compares the list with the code and `CHANGELOG.md`.
- **D109** (developer) The site names its author. The front page is published from `main` and only the archived pages from their tags, so a correction does not need a release.
- **D110** (developer) The programming language is neither declared nor part of an engine id. The specification never required it, only its examples did; the schema required `language`, which nothing read. The field is still accepted, so projects of 0.1.0 stay valid. A suffix is used only when a node has several engines.
- **D111** (developer) New layout (sections 4.4 and 5.2): the file name says what a unit is, engines are declared in `node.json`, the domain is optional and what the tool uses goes to `.lod/`, in the manner of `.github/`. Reason: in the demonstration 26 of 57 files were manifests or states and the code was eight folders deep. Small projects use the same layout with fewer levels, instead of a separate mode. Code stays in `src/`, which keeps the allowlist of `package`. The specification changes first; the tool follows.
- **D112** (developer) Agents are assigned by type of work and unit, not by path. The master AI plans the distribution before sending agents, and it is part of the base version that `verify` reads. This was the intent from the start; paths in `areas` depended on the folder names.
- **D113** (developer) The next release is published only after every open issue is closed.
- **D114** (developer) Each resolved issue raises the third number of the version by one (0.1.0 to 0.1.1). With D113, the versions in between are not published.
- **D115** (developer) Replaces D113: a release is published when its goal is reached, not when every issue is closed. The goals of 0.2.0 and 1.0.0 are in `docs/versioning.md`.
- **D116** (developer) Branches: one per issue, a `snapshot/*` per milestone, `main` and `release`. Snapshots are kept as a record of each stage.
- **D117** Versions that are not published are listed in `VERSION` without releases, and projects only pin published ones: the wrapper could not download the others.
- **D118** A new unit counts for an assignment only if its folder and its id are new, so an agent gains nothing by claiming the id of an assigned unit. `state.json` is `configuration`: it changes only through `approve`.
- **D119** `upgrade` converts only the `areas` that `init` wrote. Other patterns depend on what the developer meant, so they are kept, still work and are named in the output.
