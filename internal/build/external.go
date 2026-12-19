package build

import (
	"path"
	"slices"

	"arch-lod/internal/diag"
	"arch-lod/internal/repo"
)

// unacknowledged reports units that depend on an external never verified against
// the real service and not listed in "acknowledged_externals" of the blueprint.
func unacknowledged(acknowledged []string, units []*repo.Unit) (found diag.List) {
	never := map[string]bool{}
	for _, u := range units {
		never[u.ID] = u.Kind == "external" && u.VerifiedAgainstReal == "never" && !slices.Contains(acknowledged, u.ID)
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
