package rulefixes

import (
	"strings"

	"github.com/pjkaufman/go-go-gadgets/epub-lint/internal/epub-check/positions"
)

func FixUnrecognizedElement(line, column int, elementName, contents string) (edits []positions.TextEdit) {
	offset := positions.GetPositionOffset(contents, line, column)
	if offset == -1 || elementName == "" {
		return
	}

	lineStart := strings.LastIndex(contents[:offset], "\n") + 1
	lineEnd := strings.Index(contents[offset:], "\n")
	if lineEnd == -1 {
		lineEnd = len(contents)
	} else {
		lineEnd += offset
	}

	openStart := -1
	openEnd := -1
	closestDistance := len(contents) + 1
	for searchFrom := lineStart; searchFrom < lineEnd; {
		tagStart := strings.IndexByte(contents[searchFrom:lineEnd], '<')
		if tagStart == -1 {
			break
		}
		tagStart += searchFrom
		tagName, _, tagEnd, ok := readTag(contents, tagStart)
		if ok && tagName == elementName {
			distance := tagStart - offset
			if distance < 0 {
				distance = -distance
			}
			if distance < closestDistance {
				openStart, openEnd = tagStart, tagEnd
				closestDistance = distance
			}
		}
		searchFrom = tagStart + 1
	}
	if openStart == -1 {
		return
	}

	tagName, attributes, _, _ := readTag(contents, openStart)
	sentence := make([]string, 0, len(attributes)+1)
	for _, word := range append([]string{tagName}, attributes...) {
		word = strings.Trim(word, "_")
		if word != "" {
			sentence = append(sentence, strings.ReplaceAll(word, "_", "'"))
		}
	}
	if len(sentence) == 0 {
		return
	}

	edits = append(edits, positions.TextEdit{
		Range: positions.Range{
			Start: positions.IndexToPosition(contents, openStart),
			End:   positions.IndexToPosition(contents, openEnd),
		},
		NewText: "&lt;" + strings.Join(sentence, " ") + "&gt;",
	})

	closeStart, closeEnd := findClosingTag(contents, openEnd, tagName)
	if closeStart != -1 {
		edits = append(edits, positions.TextEdit{
			Range: positions.Range{
				Start: positions.IndexToPosition(contents, closeStart),
				End:   positions.IndexToPosition(contents, closeEnd),
			},
		})
	}

	return
}

func readTag(contents string, start int) (name string, attributes []string, end int, ok bool) {
	if start < 0 || start >= len(contents) || contents[start] != '<' || start+1 >= len(contents) {
		return
	}

	nameStart := start + 1
	if contents[nameStart] == '/' || contents[nameStart] == '!' || contents[nameStart] == '?' {
		return
	}

	nameEnd := nameStart
	for nameEnd < len(contents) && !isTagDelimiter(contents[nameEnd]) {
		nameEnd++
	}
	if nameEnd == nameStart {
		return
	}
	name = contents[nameStart:nameEnd]

	quote := byte(0)
	end = nameEnd
	for ; end < len(contents); end++ {
		switch contents[end] {
		case '\'', '"':
			if quote == 0 {
				quote = contents[end]
			} else if quote == contents[end] {
				quote = 0
			}
		case '>':
			if quote == 0 {
				end++
				ok = true
				attributes = readAttributeNames(contents[nameEnd : end-1])
				return
			}
		}
	}
	return "", nil, 0, false
}

func readAttributeNames(attributes string) (names []string) {
	for i := 0; i < len(attributes); {
		for i < len(attributes) && (isSpace(attributes[i]) || attributes[i] == '/') {
			i++
		}
		start := i
		for i < len(attributes) && !isSpace(attributes[i]) && attributes[i] != '=' && attributes[i] != '/' {
			i++
		}
		if start == i {
			i++
			continue
		}
		names = append(names, attributes[start:i])

		for i < len(attributes) && isSpace(attributes[i]) {
			i++
		}
		if i < len(attributes) && attributes[i] == '=' {
			i++
			for i < len(attributes) && isSpace(attributes[i]) {
				i++
			}
			if i < len(attributes) && (attributes[i] == '\'' || attributes[i] == '"') {
				quote := attributes[i]
				i++
				for i < len(attributes) && attributes[i] != quote {
					i++
				}
				if i < len(attributes) {
					i++
				}
			} else {
				for i < len(attributes) && !isSpace(attributes[i]) {
					i++
				}
			}
		}
	}
	return
}

func findClosingTag(contents string, from int, elementName string) (start, end int) {
	closingTag := "</" + elementName
	for searchFrom := from; searchFrom < len(contents); {
		tagStart := strings.Index(contents[searchFrom:], closingTag)
		if tagStart == -1 {
			return -1, -1
		}
		tagStart += searchFrom
		nameEnd := tagStart + len(closingTag)
		if nameEnd < len(contents) && (contents[nameEnd] == '>' || isSpace(contents[nameEnd])) {
			tagEnd := strings.IndexByte(contents[nameEnd:], '>')
			if tagEnd == -1 {
				return -1, -1
			}
			return tagStart, nameEnd + tagEnd + 1
		}
		searchFrom = tagStart + 1
	}
	return -1, -1
}

func isTagDelimiter(value byte) bool {
	return isSpace(value) || value == '/' || value == '>'
}

func isSpace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\r'
}
