# Releases

Each operating system has its own GitHub release, tagged `<os>-v<version>`, so a failure in one does not hold back the others. [VERSION](../VERSION) lists every version with its releases; the files are in [GitHub Releases](https://github.com/ygorPaulo074/layer-oriented-architecture/releases).

## Files of version 0.1.0

| System | Processor | Release | File |
|---|---|---|---|
| Windows | x86-64 | `windows-v0.1.0` | `arch-lod_0.1.0_windows_amd64.zip` |
| Windows | arm64 | `windows-v0.1.0` | `arch-lod_0.1.0_windows_arm64.zip` |
| Linux | x86-64 | `linux-v0.1.0` | `arch-lod_0.1.0_linux_amd64.tar.gz` |
| Linux | arm64 | `linux-v0.1.0` | `arch-lod_0.1.0_linux_arm64.tar.gz` |
| macOS | Intel | `darwin-v0.1.0` | `arch-lod_0.1.0_darwin_amd64.tar.gz` |
| macOS | Apple silicon | `darwin-v0.1.0` | `arch-lod_0.1.0_darwin_arm64.tar.gz` |

Every release also has a `checksums.txt` with the SHA-256 of its files. Later versions follow the same names. The binaries are not signed: Windows and macOS may warn when a file downloaded by a browser is opened.

## Installing

The [README](../README.md#install) has the command for each system and the manual steps. The scripts install in:

| System | Folder |
|---|---|
| Linux, macOS | `~/.local/bin` |
| Windows | `%LOCALAPPDATA%\arch-lod\bin`, added to the `PATH` of the user |

A project does not depend on the installed command: the wrapper that `init` writes (`arch-lod`, `arch-lod.cmd`, `arch-lod.ps1`) downloads the version pinned in `tool_version`, checks its SHA-256 and keeps it in a cache. `arch-lod upgrade` changes the pinned version.

## Making a release

See [versioning](versioning.md#making-a-release).
