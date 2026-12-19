package repo

import (
	"regexp"
	"strings"
)

// Glob turns a pattern with * and ** into a regular expression.
func Glob(pattern string) *regexp.Regexp {
	expr := regexp.QuoteMeta(pattern)
	expr = strings.NewReplacer(`\*\*/`, `(.*/)?`, `\*\*`, `.*`, `\*`, `[^/]*`, `\?`, `[^/]`).Replace(expr)
	return regexp.MustCompile("^" + expr + "$")
}
