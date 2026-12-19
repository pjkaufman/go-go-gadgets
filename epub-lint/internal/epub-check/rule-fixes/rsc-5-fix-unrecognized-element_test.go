//go:build unit

package rulefixes_test

import (
	"strings"
	"testing"

	rulefixes "github.com/pjkaufman/go-go-gadgets/epub-lint/internal/epub-check/rule-fixes"
)

func TestFixUnrecognizedElement(t *testing.T) {
	t.Parallel()

	const input = `<p><Swashbuckler of="" world_s="" __leading_="x" trailing__="">Ahoy!</Swashbuckler></p>`
	edits := rulefixes.FixUnrecognizedElement(1, strings.Index(input, "Swashbuckler")+1, "Swashbuckler", input)

	checkFinalOutputMatches(t, input, `<p>&lt;Swashbuckler of world's leading trailing&gt;Ahoy!</p>`, edits...)
}

func TestFixUnrecognizedElementWithoutClosingTag(t *testing.T) {
	t.Parallel()

	const input = `<p><_Heal_>Ahoy!</p>`
	edits := rulefixes.FixUnrecognizedElement(1, strings.Index(input, "_Heal_")+1, "_Heal_", input)

	checkFinalOutputMatches(t, input, `<p>&lt;Heal&gt;Ahoy!</p>`, edits...)
}

func TestFixUnrecognizedElementDoesNotChangeStandardHTMLTags(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"span", "dc:title", "package"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			input := "<p><" + name + ">text</" + name + "></p>"
			edits := rulefixes.FixUnrecognizedElement(1, strings.Index(input, name)+1, name, input)

			checkFinalOutputMatches(t, input, input, edits...)
		})
	}
}
