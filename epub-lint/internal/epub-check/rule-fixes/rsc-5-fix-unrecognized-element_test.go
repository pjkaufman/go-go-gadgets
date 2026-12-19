//go:build unit

package rulefixes_test

import (
	"strings"
	"testing"

	rulefixes "github.com/pjkaufman/go-go-gadgets/epub-lint/internal/epub-check/rule-fixes"
)

type fixUnrecognizedElementTestCase struct {
	input       string
	elementName string
	expected    string
}

var fixUnrecognizedElementTestCases = map[string]fixUnrecognizedElementTestCase{
	"Converting an element and its attributes into sentence-like text": {
		input:       `<p><Swashbuckler of="" world_s="" __leading_="x" trailing__="">Ahoy!</Swashbuckler></p>`,
		elementName: "Swashbuckler",
		expected:    `<p>&lt;Swashbuckler of world's leading trailing&gt;Ahoy!</p>`,
	},
	"Trimming underscores from an element without a closing tag": {
		input:       `<p><_Heal_>Ahoy!</p>`,
		elementName: "_Heal_",
		expected:    `<p>&lt;Heal&gt;Ahoy!</p>`,
	},
	"Leaving standard HTML elements unchanged": {
		input:       `<p><span class="standard">text</span></p>`,
		elementName: "span",
		expected:    `<p><span class="standard">text</span></p>`,
	},
	"Leaving standard namespaced elements unchanged": {
		input:       `<p><dc:title>text</dc:title></p>`,
		elementName: "dc:title",
		expected:    `<p><dc:title>text</dc:title></p>`,
	},
	"Leaving standard XML elements unchanged": {
		input:       `<p><package>text</package></p>`,
		elementName: "package",
		expected:    `<p><package>text</package></p>`,
	},
}

func TestFixUnrecognizedElement(t *testing.T) {
	t.Parallel()

	for name, args := range fixUnrecognizedElementTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			column := strings.Index(args.input, args.elementName) + 1
			edits := rulefixes.FixUnrecognizedElement(1, column, args.elementName, args.input)

			checkFinalOutputMatches(t, args.input, args.expected, edits...)
		})
	}
}
