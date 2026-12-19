package dist

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

var (
	areasField = regexp.MustCompile(`"areas"\s*:\s*\[[^\]]*\]`)
	// typeOf has the patterns init wrote in 0.1.0.
	typeOf = map[string]string{"core/**/engine/**": "engine", "core/**/tests/manual/**": "test"}
)

// convertAreas replaces the areas of 0.1.0 by types where the meaning is known and
// keeps the rest of the file as it was. It returns the agents it did not convert.
func convertAreas(data []byte) (out []byte, converted, unconverted []string) {
	var b struct {
		Agents []struct {
			ID          string   `json:"id"`
			Areas       []string `json:"areas"`
			ProposeOnly []string `json:"propose_only"`
		} `json:"agents"`
	}
	if json.Unmarshal(schema.Clean(data), &b) != nil {
		return data, nil, nil
	}
	fields := areasField.FindAllIndex(data, -1)
	withAreas := 0
	for _, a := range b.Agents {
		if a.Areas != nil {
			withAreas++
		}
	}
	last, field := 0, 0
	for _, a := range b.Agents {
		if a.Areas == nil {
			continue
		}
		var types []string
		for _, pattern := range a.Areas {
			if t := typeOf[pattern]; t != "" {
				types = append(types, `"`+t+`"`)
			}
		}
		// The n-th field belongs to the n-th agent only if nothing else has that name.
		if len(types) != len(a.Areas) || len(types) == 0 || len(a.ProposeOnly) > 0 || len(fields) != withAreas {
			unconverted = append(unconverted, a.ID)
		} else {
			out = append(append(out, data[last:fields[field][0]]...), `"types": [`+strings.Join(types, ", ")+"]"...)
			last = fields[field][1]
			converted = append(converted, a.ID)
		}
		field++
	}
	return append(out, data[last:]...), converted, unconverted
}
