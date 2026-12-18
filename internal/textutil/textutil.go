// Package textutil provides small deterministic text helpers.
package textutil

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var titleCaser = cases.Title(language.English)

// Title returns s with surrounding whitespace trimmed and words title-cased.
func Title(s string) string {
	return titleCaser.String(strings.TrimSpace(s))
}
