# Validation of hypotheses

## Specobject output for OpenFastTrace (experimental)

`arch-lod trace --oft` emits the types `rule` and `impl`. Run by the developer on 2026-12-18 with OpenFastTrace 4.12.1 (image `eclipse-temurin:17-jre`):

| Case | OFT output | As expected |
|---|---|---|
| `init` example | `ok - 5 total` | yes |
| conformance `tags` | `not ok - 5 total, 1 direct`: only `r.unused` uncovered | yes |
| conformance `tags-broken` | `not ok - 6 total, 6 direct`: `orphaned`, `outdated`, `predated` | yes |

**Confirmed:** import, dotted and hyphenated ids, coverage through specobject, revision difference.
**Pending:** orphan chain with more than one level, unusual extension.
**Limit:** OFT counts a tag in dead code as coverage; the `weak` strength and a wrong engine header only show in `arch-lod`.
