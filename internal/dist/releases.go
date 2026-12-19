package dist

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

// ReleasesURL lists the published releases of the tool.
const ReleasesURL = "https://api.github.com/repos/ygorPaulo074/layer-oriented-architecture/releases?per_page=100"

// Published returns the versions published for this system, newest first. Each
// system has its own releases, tagged <os>-v<version>. url "off" disables the
// network. Nothing about the user or the project is sent.
func Published(url string) ([]string, error) {
	if url == "off" {
		return nil, errors.New("release list disabled")
	}
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", meta.CommandName)
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release list: HTTP %d", response.StatusCode)
	}
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&releases); err != nil {
		return nil, err
	}
	var versions []string
	for _, r := range releases {
		// The strict format keeps outside text out of paths and URLs.
		if v, ours := strings.CutPrefix(r.Tag, runtime.GOOS+"-v"); ours && !r.Draft && !r.Prerelease && semver.MatchString(v) {
			versions = append(versions, v)
		}
	}
	slices.SortFunc(versions, func(a, b string) int { return compare(b, a) })
	return versions, nil
}

func compare(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i := range left {
		x, _ := strconv.Atoi(left[i])
		y, _ := strconv.Atoi(right[i])
		if c := cmp.Compare(x, y); c != 0 {
			return c
		}
	}
	return 0
}
