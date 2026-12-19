package build

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/chain"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

var trailCodes = []string{"trail_broken", "trail_missing"}

// integrity verifies every chain and checkpoint (section 12.1). A file that is
// not in the checkout only blocks on a destination declared authoritative.
func integrity(fsys fs.FS, config repo.Config) (found, unavailable diag.List) {
	checkpoints := lock.Checkpoints(fsys)
	_, breaks := chain.Verify(fsys, config.TrailFolders())
	lost, missing := chain.CheckCheckpoints(fsys, checkpoints)
	for _, b := range append(breaks, lost...) {
		found.Add("trail_broken", b.File, "", b.Line)
	}
	for _, name := range missing {
		authoritative := slices.ContainsFunc(config.TrailFolders(), func(folder string) bool {
			return strings.HasPrefix(name, folder+"/") && config.Authoritative(folder)
		})
		if authoritative {
			found.Add("trail_missing", name, "")
		} else {
			unavailable.Add("trail_unavailable", name, "")
		}
	}
	return found, unavailable
}
