package epubhandler

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pjkaufman/go-go-gadgets/epub-lint/internal/linter"
)

const tlNoteFileName = "tl_notes.xhtml"

var (
	translatorNoteReferencePattern = regexp.MustCompile(`<a id="note_ref_(\d+)" href="([^"]+)#tl_note_(\d+)"><sup>(\d+)</sup></a>`)
	translatorNoteListItemPattern  = regexp.MustCompile(`(?s)<li id="tl_note_(\d+)">(.*?)<br/><a href="([^"]+)#note_ref_(\d+)">Back to Reference</a></li>\n?`)
	translatorNoteListPattern      = regexp.MustCompile(`(?s)(<ol[^>]*>).*?(</ol>)`)
)

var defaultTLNoteContents = `<?xml version='1.0' encoding='utf-8'?>
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
    <title>Translator's Notes</title>
</head>
<body>
    <h3>Translator's Notes</h3>
    <ol>
				%s</ol>
</body>
</html>
`

type translatorNoteRecord struct {
	number   int
	content  string
	backlink string
}

func MoveTranslatorsNotes(spineOrder []string, opfFolder, ncxFilename, opfFilename, navFilename string, nameToUpdatedContents map[string]string, getContentByFileName func(string) (string, error), fileExists func(string) bool) (int, bool, error) {
	var (
		fullFilePaths   = make([]string, len(spineOrder))
		lastContentPath string
	)
	for i, file := range spineOrder {
		fullFilePaths[i] = path.Join(opfFolder, file)
		lastContentPath = fullFilePaths[i]
	}

	tlNotesFilePath, relativePath := getTranslatorNotesPaths(lastContentPath, opfFolder)
	tlNotesFileExists := tlNotesFilePath != "" && fileExists(tlNotesFilePath)

	var (
		existingNotesContents string
		existingNotes         []translatorNoteRecord
		maxNoteNumber         int
	)
	if tlNotesFileExists {
		var err error
		existingNotesContents, err = getContentByFileName(tlNotesFilePath)
		if err != nil {
			return 0, tlNotesFileExists, err
		}

		existingNotes, maxNoteNumber, err = parseTranslatorNoteItems(existingNotesContents)
		if err != nil {
			return 0, tlNotesFileExists, err
		}
	}

	var (
		newNotes            []translatorNoteRecord
		translatorNoteCount int
		startingNumber      = maxNoteNumber
	)
	for _, fullFilePath := range fullFilePaths {
		if fullFilePath == tlNotesFilePath {
			continue
		}

		contents, err := getContentByFileName(fullFilePath)
		if err != nil {
			return 0, tlNotesFileExists, err
		}

		nameParts := strings.Split(fullFilePath, "/")
		var fileTranslatorNotes []string
		contents, fileTranslatorNotes, startingNumber, err = linter.GetTranslatorsNotes(contents, nameParts[len(nameParts)-1], tlNoteFileName, startingNumber)
		if err != nil {
			return 0, tlNotesFileExists, err
		}

		translatorNoteCount += len(fileTranslatorNotes)
		for _, noteItem := range fileTranslatorNotes {
			noteNumber, noteContent, backlink, err := parseTranslatorNoteItem(noteItem)
			if err != nil {
				return 0, tlNotesFileExists, err
			}
			newNotes = append(newNotes, translatorNoteRecord{
				number:   noteNumber,
				content:  noteContent,
				backlink: backlink,
			})
		}

		nameToUpdatedContents[fullFilePath] = contents
	}

	if len(newNotes) == 0 && !tlNotesFileExists {
		return translatorNoteCount, tlNotesFileExists, nil
	}

	allNotes := make([]translatorNoteRecord, 0, len(existingNotes)+len(newNotes))
	allNotes = append(allNotes, existingNotes...)
	allNotes = append(allNotes, newNotes...)
	references, err := collectTranslatorNoteReferences(fullFilePaths, tlNotesFilePath, nameToUpdatedContents)
	if err != nil {
		return 0, tlNotesFileExists, err
	}
	if len(references) != len(allNotes) {
		return 0, tlNotesFileExists, fmt.Errorf("found %d translator's note references but %d translator's note entries", len(references), len(allNotes))
	}

	notesByNumber := make(map[int]translatorNoteRecord, len(allNotes))
	for _, note := range allNotes {
		if _, exists := notesByNumber[note.number]; exists {
			return 0, tlNotesFileExists, fmt.Errorf("duplicate translator's note number %d", note.number)
		}
		notesByNumber[note.number] = note
	}

	slices.SortFunc(references, func(a, b translatorNoteReference) int {
		if a.fileIndex != b.fileIndex {
			return a.fileIndex - b.fileIndex
		}
		return a.position - b.position
	})

	orderedNotes := make([]translatorNoteRecord, 0, len(references))
	renumberedByOldNumber := make(map[int]int, len(references))
	seenReferences := make(map[int]struct{}, len(references))
	for i, reference := range references {
		if _, exists := seenReferences[reference.number]; exists {
			return 0, tlNotesFileExists, fmt.Errorf("duplicate translator's note reference %d", reference.number)
		}
		seenReferences[reference.number] = struct{}{}
		note, ok := notesByNumber[reference.number]
		if !ok {
			return 0, tlNotesFileExists, fmt.Errorf("translator's note reference %d has no matching note entry", reference.number)
		}
		note.number = i + 1
		orderedNotes = append(orderedNotes, note)
		renumberedByOldNumber[reference.number] = i + 1
	}

	for fullFilePath, contents := range nameToUpdatedContents {
		if fullFilePath == tlNotesFilePath {
			continue
		}
		contents, err := renumberTranslatorNoteReferences(contents, renumberedByOldNumber)
		if err != nil {
			return 0, tlNotesFileExists, fmt.Errorf("failed to update translator's note references in %q: %w", fullFilePath, err)
		}
		nameToUpdatedContents[fullFilePath] = contents
	}

	var translatorNoteListItems []string
	for _, note := range orderedNotes {
		translatorNoteListItems = append(translatorNoteListItems, formatTranslatorNoteItem(note))
	}

	if tlNotesFileExists {
		updatedNotesContents, err := replaceTranslatorNoteItems(existingNotesContents, translatorNoteListItems)
		if err != nil {
			return 0, tlNotesFileExists, err
		}
		nameToUpdatedContents[tlNotesFilePath] = updatedNotesContents
	} else {
		nameToUpdatedContents[tlNotesFilePath] = fmt.Sprintf(defaultTLNoteContents, strings.Join(translatorNoteListItems, "				"))

		opfFileContents, err := getContentByFileName(opfFilename)
		if err != nil {
			return 0, tlNotesFileExists, err
		}
		opfFileContents = AddFileToOpf(opfFileContents, relativePath, "tl_notes", "application/xhtml+xml")
		nameToUpdatedContents[opfFilename] = opfFileContents

		if ncxFilename != "" {
			ncxFileContents, err := getContentByFileName(ncxFilename)
			if err != nil {
				return 0, tlNotesFileExists, err
			}

			ncxFileContents = AddFileToNcx(ncxFileContents, relativePath, "Translator's Notes", "tl_notes")
			nameToUpdatedContents[ncxFilename] = ncxFileContents
		}

		if navFilename != "" {
			var (
				navFolderPath = filepath.Dir(navFilename) // used instead of the file path as that results in an additional "../" being added
			)
			navFileContents, err := getContentByFileName(navFilename)
			if err != nil {
				return 0, tlNotesFileExists, err
			}

			var relativeTlNotesPath string
			relativeTlNotesPath, err = filepath.Rel(navFolderPath, tlNotesFilePath)
			if err != nil {
				return 0, tlNotesFileExists, fmt.Errorf("Failed to determine relative path between nav file %q and file %q: %w", navFilename, tlNotesFilePath, err)
			}

			relativeTlNotesPath = filepath.ToSlash(relativeTlNotesPath)
			nameToUpdatedContents[navFilename] = AddFileToNav(navFileContents, relativeTlNotesPath, "Translator's Notes")
		}
	}

	return translatorNoteCount, tlNotesFileExists, nil
}

type translatorNoteReference struct {
	number    int
	fileIndex int
	position  int
}

func collectTranslatorNoteReferences(spinePaths []string, notesFilePath string, updatedContents map[string]string) ([]translatorNoteReference, error) {
	var references []translatorNoteReference
	for fileIndex, filePath := range spinePaths {
		if filePath == notesFilePath {
			continue
		}
		contents, ok := updatedContents[filePath]
		if !ok {
			continue
		}
		for _, match := range translatorNoteReferencePattern.FindAllStringSubmatchIndex(contents, -1) {
			number, err := strconv.Atoi(contents[match[2]:match[3]])
			if err != nil {
				return nil, fmt.Errorf("invalid translator's note reference number in %q: %w", filePath, err)
			}
			noteNumber, err := strconv.Atoi(contents[match[6]:match[7]])
			if err != nil {
				return nil, fmt.Errorf("invalid linked translator's note number in %q: %w", filePath, err)
			}
			displayNumber, err := strconv.Atoi(contents[match[8]:match[9]])
			if err != nil {
				return nil, fmt.Errorf("invalid displayed translator's note number in %q: %w", filePath, err)
			}
			if number != noteNumber || number != displayNumber {
				return nil, fmt.Errorf("translator's note reference %d in %q has inconsistent link or display numbers", number, filePath)
			}
			references = append(references, translatorNoteReference{
				number:    number,
				fileIndex: fileIndex,
				position:  match[0],
			})
		}
	}
	return references, nil
}

func renumberTranslatorNoteReferences(contents string, newNumbers map[int]int) (string, error) {
	var replaceErr error
	updatedContents := translatorNoteReferencePattern.ReplaceAllStringFunc(contents, func(reference string) string {
		match := translatorNoteReferencePattern.FindStringSubmatch(reference)
		oldNumber, err := strconv.Atoi(match[1])
		if err != nil {
			replaceErr = err
			return reference
		}
		newNumber, ok := newNumbers[oldNumber]
		if !ok {
			replaceErr = fmt.Errorf("no updated number for reference %d", oldNumber)
			return reference
		}
		return fmt.Sprintf(`<a id="note_ref_%d" href="%s#tl_note_%d"><sup>%d</sup></a>`, newNumber, match[2], newNumber, newNumber)
	})
	return updatedContents, replaceErr
}

func parseTranslatorNoteItems(contents string) ([]translatorNoteRecord, int, error) {
	matches := translatorNoteListItemPattern.FindAllStringSubmatch(contents, -1)
	notes := make([]translatorNoteRecord, 0, len(matches))
	maxNumber := 0
	for _, match := range matches {
		noteNumber, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, 0, fmt.Errorf("invalid translator's note item number: %w", err)
		}
		backlinkNumber, err := strconv.Atoi(match[4])
		if err != nil {
			return nil, 0, fmt.Errorf("invalid translator's note backlink number: %w", err)
		}
		if noteNumber != backlinkNumber {
			return nil, 0, fmt.Errorf("translator's note item %d links back to reference %d", noteNumber, backlinkNumber)
		}
		notes = append(notes, translatorNoteRecord{
			number:   noteNumber,
			content:  match[2],
			backlink: match[3],
		})
		if noteNumber > maxNumber {
			maxNumber = noteNumber
		}
	}
	return notes, maxNumber, nil
}

func parseTranslatorNoteItem(item string) (int, string, string, error) {
	match := translatorNoteListItemPattern.FindStringSubmatch(item)
	if match == nil {
		return 0, "", "", fmt.Errorf("failed to parse generated translator's note item %q", item)
	}
	noteNumber, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, "", "", fmt.Errorf("invalid generated translator's note number: %w", err)
	}
	return noteNumber, match[2], match[3], nil
}

func formatTranslatorNoteItem(note translatorNoteRecord) string {
	return fmt.Sprintf(`<li id="tl_note_%d">%s<br/><a href="%s#note_ref_%d">Back to Reference</a></li>`+"\n",
		note.number, note.content, note.backlink, note.number)
}

func replaceTranslatorNoteItems(contents string, items []string) (string, error) {
	match := translatorNoteListPattern.FindStringSubmatchIndex(contents)
	if match == nil {
		return "", errors.New("existing translator's notes file does not contain an ordered list")
	}
	listContents := "\n				" + strings.Join(items, "				")
	return contents[:match[3]] + listContents + contents[match[4]:], nil
}

func getTranslatorNotesPaths(lastContentPath, opfFolder string) (string, string) {
	if lastContentPath == "" {
		return "", ""
	}
	if opfFolder == "." {
		opfFolder = ""
	}

	pathParts := strings.Split(lastContentPath, "/")
	htmlFolderPath := opfFolder
	relativePath := tlNoteFileName
	if len(pathParts) > 1 {
		htmlFolderPath = strings.Join(pathParts[:len(pathParts)-1], "/")
	}
	if len(pathParts) > 2 {
		relativePath = path.Join(strings.Join(pathParts[1:len(pathParts)-1], "/"), tlNoteFileName)
	}

	tlNotesFilePath := tlNoteFileName
	if htmlFolderPath != "" {
		tlNotesFilePath = path.Join(htmlFolderPath, tlNoteFileName)
	}
	if opfFolder == "" {
		relativePath = tlNotesFilePath
	}
	return tlNotesFilePath, relativePath
}
