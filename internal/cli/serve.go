package cli

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/mcp"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/ui"
)

func runMCP(c command) int {
	if err := mcp.Serve(c.in, c.out, c.dir, Run); err != nil {
		return c.govFailed(err)
	}
	return ExitOK
}

// runMCPConfig prints what to add to a client; it never writes (section 13.4).
func runMCPConfig(c command) int {
	absolute, err := filepath.Abs(c.dir)
	if err != nil {
		return c.govFailed(err)
	}
	configs := mcp.Config(c.values["--client"], filepath.ToSlash(c.dir), filepath.ToSlash(absolute))
	if len(configs) == 0 {
		fmt.Fprintln(c.errOut, messages.Format("mcp_clients", strings.Join(mcp.Clients(), ", ")))
		return ExitUsage
	}
	c.emit(map[string]any{"clients": configs}, func() {
		for _, item := range configs {
			fmt.Fprintf(c.out, "# %s: %s\n%s\n\n", item.Client, item.File, item.Content)
		}
	})
	return ExitOK
}

func runUI(c command) int {
	port, err := strconv.Atoi(cmp.Or(c.values["--port"], "0"))
	if err != nil {
		return c.govFailed(err)
	}
	if _, err := os.Stat(c.dir + "/blueprint.json"); err != nil {
		return c.govFailed(err)
	}
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return c.govFailed(err)
	}
	token := rand.Text()
	c.say("ui_listening", fmt.Sprintf("http://%s/?token=%s", listener.Addr(), token))
	server := &http.Server{Handler: ui.Handler(c.dir, token, c.recordConfig), ReadHeaderTimeout: 10 * time.Second}
	return c.govFailed(server.Serve(listener))
}

// recordConfig writes the blueprint change to the trail.
func (c command) recordConfig(before, after []byte) {
	_, err := c.write(repo.Load(os.DirFS(c.dir)).Config, logline.Record{
		Type: "event", Source: meta.CommandName, Env: "local",
		Data: map[string]any{"file": "blueprint.json", "before": fmt.Sprintf("%x", sha256.Sum256(before)), "after": fmt.Sprintf("%x", sha256.Sum256(after))},
	})
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("log_failed", err))
	}
}
