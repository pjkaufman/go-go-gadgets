package linter

import (
	"regexp"
	"unicode"
	"unicode/utf8"
)

var (
	blankLineRegex                                = regexp.MustCompile(`([ \t]*\n){2,}`)
	paragraphElRemoveEndingInternalSpacingRegex   = regexp.MustCompile(`\s*\n\s*<\/p>`)
	paragraphElRemoveStartingInternalSpacingRegex = regexp.MustCompile(`(<p[^\n>]*>)\s*\n\s*`)
)

func CleanupHtmlSpacing(text string) string {
	// general whitespace
	text = removeStartingSpacing(text)
	text = removeEndingSpacing(text)
	text = blankLineRegex.ReplaceAllString(text, "\n") // remove blank lines

	// html whitespace
	text = paragraphElRemoveEndingInternalSpacingRegex.ReplaceAllString(text, "</p>")
	text = paragraphElRemoveStartingInternalSpacingRegex.ReplaceAllString(text, "$1")

	return text
}

func removeStartingSpacing(text string) string {
	for index, r := range text {
		if !unicode.IsSpace(r) {
			return text[index:]
		}
	}

	return text
}

func removeEndingSpacing(text string) string {
	for index := len(text); index > 0; {
		r, size := utf8.DecodeLastRuneInString(text[:index])

		if !unicode.IsSpace(r) {
			return text[:index] + "\n"
		}

		index -= size
	}

	return text
}
