package analyzer

import (
	"strings"
	"unicode"
)

// Analyze performs the deterministic normalization used by ingestion. It does
// not build an index; it prepares validated text and statistics for persistence.
func Analyze(text string) (normalized string, tokens []string) {
	var builder strings.Builder
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
		} else {
			builder.WriteByte(' ')
		}
	}
	normalized = strings.Join(strings.Fields(builder.String()), " ")
	if normalized != "" {
		tokens = strings.Fields(normalized)
	}
	return normalized, tokens
}
