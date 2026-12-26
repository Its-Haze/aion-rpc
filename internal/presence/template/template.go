// Package template renders a Discord presence details/state line by plain
// {token} substitution: no logic, no conditionals, deliberately not text/template.
package template

import (
	"regexp"
	"slices"
	"strings"
)

// emptyMark stands in for a known token that resolved to empty, so cleanup can
// tell "author typed nothing here" from "token collapsed to nothing".
const emptyMark = "\x00"

// separators are trimmed when they dangle at an end or pile up after a token
// collapses. U+00B7 is the middot this app's own stat lines use; U+2022 the bullet.
const separators = "-|\u2022\u00b7"

var (
	tokenRe = regexp.MustCompile(`\{([a-zA-Z][a-zA-Z0-9_]*)\}`)
	seamRe  = regexp.MustCompile(`\s*` + emptyMark + `\s*`)
	sepRun  = regexp.MustCompile(`([` + separators + `])(?:\s*[` + separators + `])+`)
	endTrim = regexp.MustCompile(`^[\s` + separators + `]+|[\s` + separators + `]+$`)
)

// tokens are the names a template can use, in the order the settings list
// them. Every situation has the same set; one without a value collapses.
var tokens = []string{
	"zone", "activity", "name", "class", "level", "cp",
	"ilvl", "server", "legion", "title", "faction",
}

// Tokens returns the names a template can use.
func Tokens() []string { return slices.Clone(tokens) }

// Render substitutes each {token} in tmpl from data. Unknown tokens stay literal
// and come back by name; a missing or empty known token collapses with its seam.
func Render(tmpl string, data map[string]string) (string, []string) {
	var unknown []string
	seen := map[string]bool{}

	out := tokenRe.ReplaceAllStringFunc(tmpl, func(m string) string {
		name := m[1 : len(m)-1]
		if !slices.Contains(tokens, name) {
			if !seen[name] {
				seen[name] = true
				unknown = append(unknown, name)
			}
			return m
		}
		if v := data[name]; v != "" {
			return v
		}
		return emptyMark
	})

	return cleanup(out), unknown
}

// cleanup removes empty-token seams, folds runs of separators left behind, and
// trims whitespace or a dangling separator at either end.
func cleanup(s string) string {
	s = collapseSeams(s)
	s = sepRun.ReplaceAllString(s, "$1")
	s = endTrim.ReplaceAllString(s, "")
	return s
}

// collapseSeams replaces each emptyMark and the whitespace around it with a
// single space, or with nothing when the seam sits at the start or end.
func collapseSeams(s string) string {
	locs := seamRe.FindAllStringIndex(s, -1)
	if locs == nil {
		return s
	}
	var b strings.Builder
	prev := 0
	for _, loc := range locs {
		b.WriteString(s[prev:loc[0]])
		if loc[0] != 0 && loc[1] != len(s) {
			b.WriteByte(' ')
		}
		prev = loc[1]
	}
	b.WriteString(s[prev:])
	return b.String()
}
