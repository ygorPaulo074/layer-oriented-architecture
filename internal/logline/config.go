package logline

import (
	"fmt"
	"path/filepath"
	"time"

	"arch-lod/internal/repo"
)

// Writers devolve um gravador por destino do tipo pasta. Banco e coletor ainda
// não existem e são devolvidos em skipped.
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
			return nil, skipped, fmt.Errorf("pasta da trail fora do projeto: %q", p)
		}
		writers = append(writers, Writer{Root: filepath.Join(dir, p), Agents: agents})
	}
	if len(writers) == 0 {
		return nil, skipped, fmt.Errorf("nenhum destino implementado: %v", skipped)
	}
	return writers, skipped, nil
}

// WindowOf lê a janela do blueprint; o padrão é 5 minutos a cada 30 segundos.
func WindowOf(config repo.Config) Window {
	w := Window{Size: 5 * time.Minute, Step: 30 * time.Second}
	if s := config.Trail.WindowSeconds; s > 0 {
		w.Size = time.Duration(s) * time.Second
	}
	if s := config.Trail.WindowIntervalSeconds; s > 0 {
		w.Step = time.Duration(s) * time.Second
	}
	return w
}
