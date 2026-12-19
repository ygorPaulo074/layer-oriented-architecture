# Changelog

## Unreleased

- Trail records carry a hash chain with checkpoints in `lock.json`; a broken chain always blocks.
- Incompatible formats: rules use `executable {form, ref}`, `profiles` replaces `environments`, decisions and proposals follow Appendix B, `trail` and `windows` follow Appendix A.
- Add versioned cross-platform release archives with SHA-256 checksums and verified user-local installers.
- Add `arch-lod --version` build metadata and current-directory initialization with confirmation for non-empty folders.
