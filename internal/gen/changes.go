package gen

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
)

// period is what one UTC day of the trail holds.
type period struct {
	total         int
	types, errors map[string]int
	slowest       map[string]float64
}

// periods groups the records by day. The days come from the data, never from the
// clock, so the same trail always gives the same digest.
type periods map[string]*period

func (p periods) add(r logline.Record) {
	if len(r.Timestamp) < 10 {
		return
	}
	day := r.Timestamp[:10]
	d := p[day]
	if d == nil {
		d = &period{types: map[string]int{}, errors: map[string]int{}, slowest: map[string]float64{}}
		p[day] = d
	}
	d.total++
	d.types[r.Type]++
	if r.Type == "error" {
		message, _ := r.Data["message"].(string)
		d.errors[oneLine(cmp.Or(message, "(no message)"))]++
	}
	if p95, ok := r.Data["p95"].(float64); ok && r.Type == "metric" && r.Class == logline.Audit {
		name, _ := r.Data["name"].(string)
		d.slowest[oneLine(name)] = max(d.slowest[oneLine(name)], p95)
	}
}

// union returns the keys of both maps, sorted.
func union[V any](a, b map[string]V) []string {
	all := slices.Concat(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b)))
	slices.Sort(all)
	return slices.Compact(all)
}

// write compares the last day that has records with the one before it.
func (p periods) write(b *strings.Builder) {
	b.WriteString("\n## Changes since the previous period\n\n")
	days := slices.Sorted(maps.Keys(p))
	switch len(days) {
	case 0:
		b.WriteString("- no records yet\n")
		return
	case 1:
		fmt.Fprintf(b, "- only one period (%s): nothing to compare\n", oneLine(days[0]))
		return
	}
	before, now := p[days[len(days)-2]], p[days[len(days)-1]]
	fmt.Fprintf(b, "A period is a UTC day with records: %s compared with %s.\n\n", days[len(days)-1], days[len(days)-2])
	fmt.Fprintf(b, "- records: %d → %d\n", before.total, now.total)
	for _, t := range union(before.types, now.types) {
		if before.types[t] != now.types[t] {
			fmt.Fprintf(b, "- %s: %d → %d\n", t, before.types[t], now.types[t])
		}
	}
	for _, message := range union(before.errors, now.errors) {
		switch {
		case before.errors[message] == 0:
			fmt.Fprintf(b, "- new error: `%s` (%d)\n", message, now.errors[message])
		case now.errors[message] == 0:
			fmt.Fprintf(b, "- error no longer seen: `%s`\n", message)
		case before.errors[message] != now.errors[message]:
			fmt.Fprintf(b, "- error `%s`: %d → %d\n", message, before.errors[message], now.errors[message])
		}
	}
	for _, name := range union(before.slowest, now.slowest) {
		old, had := before.slowest[name]
		recent, has := now.slowest[name]
		if had && has && old != recent {
			fmt.Fprintf(b, "- p95 of `%s`: %.1f ms → %.1f ms\n", name, old, recent)
		}
	}
}
