package build

import (
	"io/fs"
	"path"

	"arch-lod/internal/diag"
	"arch-lod/internal/gov"
	"arch-lod/internal/repo"
)

// unacknowledged reports units that depend on an external never verified against
// the real service, until the developer acknowledges it with `approve <external>`.
func unacknowledged(fsys fs.FS, units []*repo.Unit) (found diag.List) {
	acknowledged := map[string]bool{}
	for _, d := range gov.Decisions(fsys) {
		if d.Decision == "baseline" {
			acknowledged[d.Target] = true
		}
	}
	never := map[string]bool{}
	for _, u := range units {
		never[u.ID] = u.Kind == "external" && u.VerifiedAgainstReal == "never" && !acknowledged[u.ID]
	}
	for _, u := range units {
		for _, id := range u.Uses {
			if never[id] {
				found.Add("external_unacknowledged", path.Join(u.Dir, "manifest.json"), u.ID, id)
			}
		}
	}
	return found
}
