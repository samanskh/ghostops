package keyword

import (
	"strings"
	"unicode"
)

func KeywordFinder(message string) map[string]bool {
	words := strings.FieldsFunc(strings.ToLower(message), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
	keywords := make(map[string]bool, len(words))
	for _, word := range words {
		keywords[word] = true
	}
	return keywords
}
