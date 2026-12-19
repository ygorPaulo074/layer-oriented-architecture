package logline

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// Writers returns one writer per folder destination. Database and collector do
// not exist yet and are returned in skipped.
func Writers(dir string, config repo.Config) (writers []Writer, skipped []string, err error) {
	var agents []string
	for _, a := range config.Agents {
		agents = append(agents, a.ID)
	}
	paths := []string{}
	for _, d := range config.Trail.Destinations {
		switch {
		case d.Type != "folder":
			skipped = append(skipped, d.Type)
		case d.Path != "":
			paths = append(paths, d.Path)
		}
	}
	if len(config.Trail.Destinations) == 0 {
		paths = []string{"trail"}
	}
	for _, p := range paths {
		if !filepath.IsLocal(p) {
			return nil, skipped, fmt.Errorf("trail folder outside the project: %q", p)
		}
		writers = append(writers, Writer{Root: filepath.Join(dir, p), Agents: agents})
	}
	if len(writers) == 0 {
		return nil, skipped, fmt.Errorf("no implemented destination: %v", skipped)
	}
	return writers, skipped, nil
}

// WindowOf reads the first window of the blueprint; the default is 5 minutes
// every 30 seconds.
func WindowOf(config repo.Config) Window {
	w := Window{Size: 5 * time.Minute, Step: 30 * time.Second}
	if len(config.Windows) == 0 {
		return w
	}
	if d, err := time.ParseDuration(config.Windows[0].Duration); err == nil && d > 0 {
		w.Size = d
	}
	if d, err := time.ParseDuration(config.Windows[0].Interval); err == nil && d > 0 {
		w.Step = d
	}
	return w
}
