# Versioning

How a change becomes a release. [VERSION](../VERSION) lists every version, the [roadmap](roadmap.md) has the issues of each snapshot and [releases](releases.md) the published files.

## Branches

```
issue-30-agents ──> snapshot/1-structure ──> main ──> release ──> tag v0.2.0
```

| Branch | Receives | Merge | Kept |
|---|---|---|---|
| `issue-<number>-<name>` | the work of one issue | | deleted after the merge |
| `snapshot/<number>-<name>` | the issues of one milestone | one commit per issue (squash) | yes, as a record of the stage |
| `main` | each finished snapshot | merge commit | yes |
| `release` | `main`, when the goal of a release is reached | merge commit | yes |
| `version/<version>` | only the number of the next release | squash, into `main` | deleted after the merge |

One snapshot is open at a time, created from `main`, and one issue at a time, because each takes the next number. Work outside the theme of the open snapshot also goes into it; an issue goes directly to `main` only when no snapshot is open.

`pages/v<version>` branches are written by the documentation workflow.

## Numbers

| Number | Changes when | Published |
|---|---|---|
| third (0.1.0 to 0.1.1) | an issue is resolved | no |
| second (0.1.x to 0.2.0) | the goal of the release is reached | yes |
| first (0.x to 1.0.0) | the objectives below are met; later, an incompatible change | yes |

Versions that are not published have `-` in place of the releases in `VERSION`. `init` and `upgrade` only pin a published version, because the wrapper of a project downloads it. Issues labeled `goal` are objectives and do not raise the version by themselves.

## Goals

### 0.2.0

> A person starts a project with an AI, understands the folders and finds an error through the page, without editing JSON.

Reached when snapshots 1 to 4 are in `main` and someone did exactly that, from `init` to the error, with the built tool.

### 0.3.0

> What the configuration accepts about the trail and the decisions has effect.

Snapshot 5.

### 1.0.0

Each objective is an issue of the milestone [Release 1.0.0](https://github.com/ygorPaulo074/layer-oriented-architecture/milestone/3).

| Objective | Met when | Issue |
|---|---|---|
| Stable formats | files, commands and the adapter protocol only change incompatibly in 2.0.0 | [#32](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/32) |
| Specification met | nothing is listed as missing; what will not be done leaves the specification | [#33](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/33) |
| Real use | two projects besides the demonstration, one small and one with several domains, maintained for a month | [#34](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/34) |
| Safe upgrade | `upgrade` takes a project from 0.2.0 to 1.0.0 without manual correction or loss of history | [#35](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/35) |
| Security | the whole tool reviewed, with no serious finding open | [#36](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/36) |
| First use | someone new reaches the first build with the documentation alone | [#37](https://github.com/ygorPaulo074/layer-oriented-architecture/issues/37) |

## Resolving an issue

1. Create `issue-<number>-<name>` from the open snapshot.
2. Do the work, tests first. Add the new version to the top of `VERSION` (with `-` as releases) and of `CHANGELOG.md`, and set `ToolVersion` in `internal/meta/meta.go`.
3. Open a pull request into the snapshot, titled `<version>: <what changed>`. `Branch and version` checks the branch and the number; `Verify project` runs on the three systems.
4. Squash and merge. The issue closes by itself.

## Finishing a snapshot

Open a pull request from the snapshot into `main` and use a merge commit. Close the milestone and create the next snapshot branch from `main`.

## Making a release

1. Create `version/<version>` from `main`. Add the line of the version to `VERSION` with its three releases, set `ToolVersion` and `PublishedVersion`, and update `CHANGELOG.md`, the README and the table in [releases](releases.md). Merge it into `main`.
2. Open a pull request from `main` into `release` and use a merge commit.
3. Push the tag `v<version>` on that commit of `release`. A tag outside `release`, different from the first version in `VERSION` or without its releases listed is refused.
4. `release.yml` tests each system on x86-64 and arm64 and publishes its release. To retry one that failed, use "Re-run failed jobs"; published files never change.
5. `publish-docs.yml` then publishes the site, with the systems that came out and an archive of each version. The front page comes from `main`: to publish a correction between releases, run that workflow again with the latest tag.

An urgent correction of a published version follows the same path and is published with the number `main` has reached.

## Tools

| Tool | Does |
|---|---|
| `.github/workflows/pull-request.yml`, `scripts/versioncheck` | check the branch and the version of a pull request |
| `.github/workflows/verify.yml` | tests on pull requests, `main`, `snapshot/*` and `release` |
| `.github/workflows/close-issue.yml` | closes the issue merged into a snapshot |
| `.github/workflows/release.yml`, `release-os.yml`, `.goreleaser.yaml` | publish the tag, one release per system |
| `.github/workflows/publish-docs.yml` | publishes the site |
| Branch rules on GitHub | `release` and `snapshot/*` cannot be deleted or have their history rewritten |
