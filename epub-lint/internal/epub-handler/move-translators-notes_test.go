//go:build unit

package epubhandler_test

import (
	"fmt"
	"testing"

	_ "embed"

	epubhandler "github.com/pjkaufman/go-go-gadgets/epub-lint/internal/epub-handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type moveTranslatorsNotesTestCase struct {
	opfFolder, ncxFilename, opfFilename, navFilename string
	expectedTranslatorNoteCount                      int
	expectedFileState, validFilesToInitialContent    map[string]string // filename to content
	spineOrder                                       []string
}

var (
	//go:embed testdata/move-translators-notes/simple-html-file-no-translators-notes.xhtml
	noTranslatorNotesXhtml string
	//go:embed testdata/move-translators-notes/html-file-with-single-translators-note.html
	htmlSingleTranslatorNoteOriginal string
	//go:embed testdata/move-translators-notes/html-file-with-single-translators-note_updated.html
	htmlSingleTranslatorNoteExpected string
	//go:embed testdata/move-translators-notes/first-multiple-translators-notes.html
	htmlFirstMultipleTranslatorsNotesOriginal string
	//go:embed testdata/move-translators-notes/first-multiple-translators-notes_updated.html
	htmlFirstMultipleTranslatorsNotesExpected string
	//go:embed testdata/move-translators-notes/second-multiple-translators-notes.html
	htmlSecondMultipleTranslatorsNotesOriginal string
	//go:embed testdata/move-translators-notes/second-multiple-translators-notes_updated.html
	htmlSecondMultipleTranslatorsNotesExpected string
	//go:embed testdata/move-translators-notes/simple.opf
	opfSimpleOriginal string
	//go:embed testdata/move-translators-notes/simple_updated.opf
	opfSimpleExpected string
	//go:embed testdata/move-translators-notes/simple.ncx
	ncxSimpleOriginal string
	//go:embed testdata/move-translators-notes/simple_updated.ncx
	ncxSimpleExpected string
	//go:embed testdata/move-translators-notes/no-opf-folder.opf
	opfNoOpfFolderOriginal string
	//go:embed testdata/move-translators-notes/no-opf-folder_updated.opf
	opfNoOpfFolderExpected string
	//go:embed testdata/move-translators-notes/no-opf-folder.ncx
	ncxNoOpfFolderOriginal string
	//go:embed testdata/move-translators-notes/no-opf-folder_updated.ncx
	ncxNoOpfFolderExpected string
	//go:embed testdata/move-translators-notes/translators-notes-simple.xhtml
	xhtmlSimpleTranslatorsNotes string
	//go:embed testdata/move-translators-notes/translators-notes-complex.xhtml
	xhtmlComplexTranslatorsNotes string
	//go:embed testdata/move-translators-notes/no-opf-folder-nav.xhtml
	xhtmlNoOpfFolderNavOriginal string
	//go:embed testdata/move-translators-notes/no-opf-folder-nav_updated.xhtml
	xhtmlNoOpfFolderNavExpected string
)

var moveTranslatorsNotesTestCases = map[string]moveTranslatorsNotesTestCase{
	"When no translator's notes are present in any files, no changes are made": {
		opfFolder:   "OPS",
		ncxFilename: "OPS/toc.ncx",
		opfFilename: "OPS/content.opf",
		spineOrder: []string{
			"Text/section-0001.html",
			"Text/section-0002.html",
		},
		expectedTranslatorNoteCount: 0,
		expectedFileState: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": noTranslatorNotesXhtml,
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": noTranslatorNotesXhtml,
		},
	},
	"When a single translator's note is found, then it should be replaced with a reference and the corresponding changes should be made to the OPF and NCX files": {
		opfFolder:   "OPS",
		ncxFilename: "OPS/toc.ncx",
		opfFilename: "OPS/content.opf",
		spineOrder: []string{
			"Text/section-0001.html",
			"Text/section-0002.html",
		},
		expectedTranslatorNoteCount: 1,
		expectedFileState: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": htmlSingleTranslatorNoteExpected,
			"OPS/toc.ncx":                ncxSimpleExpected,
			"OPS/content.opf":            opfSimpleExpected,
			"OPS/Text/tl_notes.xhtml":    xhtmlSimpleTranslatorsNotes,
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": htmlSingleTranslatorNoteOriginal,
			"OPS/toc.ncx":                ncxSimpleOriginal,
			"OPS/content.opf":            opfSimpleOriginal,
		},
	},
	"When multiple translator's notes are found, then they should be replaced with a reference and the corresponding changes should be made to the OPF and NCX files": {
		opfFolder:   "OPS",
		ncxFilename: "OPS/toc.ncx",
		opfFilename: "OPS/content.opf",
		spineOrder: []string{
			"Text/section-0001.html",
			"Text/section-0002.html",
		},
		expectedTranslatorNoteCount: 4,
		expectedFileState: map[string]string{
			"OPS/Text/section-0001.html": htmlFirstMultipleTranslatorsNotesExpected,
			"OPS/Text/section-0002.html": htmlSecondMultipleTranslatorsNotesExpected,
			"OPS/toc.ncx":                ncxSimpleExpected,
			"OPS/content.opf":            opfSimpleExpected,
			"OPS/Text/tl_notes.xhtml":    xhtmlComplexTranslatorsNotes,
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/section-0001.html": htmlFirstMultipleTranslatorsNotesOriginal,
			"OPS/Text/section-0002.html": htmlSecondMultipleTranslatorsNotesOriginal,
			"OPS/toc.ncx":                ncxSimpleOriginal,
			"OPS/content.opf":            opfSimpleOriginal,
		},
	},
	"When the OPF folder is the base of the zip file and translator's notes are found, the generated file paths for tl_notes, the NCX, Nav, and OPF files is correct": {
		opfFolder:   ".", // for some reason it is represented by a period in the examples I have encountered
		ncxFilename: "toc.ncx",
		opfFilename: "content.opf",
		navFilename: "OPS/Text/nav.xhtml",
		spineOrder: []string{
			"OPS/Text/section-0001.html",
			"OPS/Text/section-0002.html",
		},
		expectedTranslatorNoteCount: 1,
		expectedFileState: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": htmlSingleTranslatorNoteExpected,
			"toc.ncx":                    ncxNoOpfFolderExpected,
			"content.opf":                opfNoOpfFolderExpected,
			"OPS/Text/tl_notes.xhtml":    xhtmlSimpleTranslatorsNotes,
			"OPS/Text/nav.xhtml":         xhtmlNoOpfFolderNavExpected,
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/section-0001.html": noTranslatorNotesXhtml,
			"OPS/Text/section-0002.html": htmlSingleTranslatorNoteOriginal,
			"toc.ncx":                    ncxNoOpfFolderOriginal,
			"content.opf":                opfNoOpfFolderOriginal,
			"OPS/Text/nav.xhtml":         xhtmlNoOpfFolderNavOriginal,
		},
	},
}

func createTestCaseFileHandlerFunction(validFilesToContent map[string]string, currentContents map[string]string) func(string) (string, error) {
	return func(s string) (string, error) {
		if content, ok := currentContents[s]; ok {
			return content, nil
		} else if content, ok := validFilesToContent[s]; ok {
			return content, nil
		}

		return "", fmt.Errorf("unexpected attempt to get file contents for file %q", s)
	}
}

func TestMoveTranslatorsNotes(t *testing.T) {
	t.Parallel()

	for name, tc := range moveTranslatorsNotesTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var nameToUpdatedFileContents = map[string]string{}

			actualTranslatorNoteCount, translatorNotesFileExists, err := epubhandler.MoveTranslatorsNotes(tc.spineOrder, tc.opfFolder, tc.ncxFilename, tc.opfFilename, tc.navFilename, nameToUpdatedFileContents, createTestCaseFileHandlerFunction(tc.validFilesToInitialContent, nameToUpdatedFileContents), func(filename string) bool {
				_, exists := tc.validFilesToInitialContent[filename]
				return exists
			})
			require.NoError(t, err)
			assert.Equal(t, tc.expectedTranslatorNoteCount, actualTranslatorNoteCount)
			assert.False(t, translatorNotesFileExists)

			for name, expectedContents := range tc.expectedFileState {
				actualContents, ok := nameToUpdatedFileContents[name]
				assert.True(t, ok, "expected file %q to be updated, but it was not", name)
				assert.Equal(t, expectedContents, actualContents, "expected file contents for %q did not match actual contents", name)
			}
		})
	}
}

func TestMoveTranslatorsNotesUpdatesExistingFileAndRenumbersInDocumentOrder(t *testing.T) {
	t.Parallel()

	const (
		firstSectionPath  = "OPS/Text/section-0001.xhtml"
		secondSectionPath = "OPS/Text/section-0002.xhtml"
		notesFilePath     = "OPS/Text/tl_notes.xhtml"
	)
	firstSection := `<html><body><p>TL Note: A newly discovered note.</p><p><a id="note_ref_1" href="tl_notes.xhtml#tl_note_1"><sup>1</sup></a></p></body></html>`
	secondSection := `<html><body><p><a id="note_ref_2" href="tl_notes.xhtml#tl_note_2"><sup>2</sup></a></p></body></html>`
	existingNotes := `<html><body><ol>
				<li id="tl_note_1">An existing note.<br/><a href="section-0002.xhtml#note_ref_1">Back to Reference</a></li>
				<li id="tl_note_2">Another existing note.<br/><a href="section-0002.xhtml#note_ref_2">Back to Reference</a></li>
</ol></body></html>`
	initialFiles := map[string]string{
		firstSectionPath:  firstSection,
		secondSectionPath: secondSection,
		notesFilePath:     existingNotes,
	}
	updatedFiles := make(map[string]string)

	count, fileExists, err := epubhandler.MoveTranslatorsNotes(
		[]string{"Text/section-0001.xhtml", "Text/section-0002.xhtml", "Text/tl_notes.xhtml"},
		"OPS",
		"",
		"OPS/content.opf",
		"",
		updatedFiles,
		createTestCaseFileHandlerFunction(initialFiles, updatedFiles),
		func(filename string) bool {
			_, exists := initialFiles[filename]
			return exists
		},
	)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.True(t, fileExists)
	assert.Equal(t, `<html><body><p><a id="note_ref_1" href="tl_notes.xhtml#tl_note_1"><sup>1</sup></a></p><p><a id="note_ref_2" href="tl_notes.xhtml#tl_note_2"><sup>2</sup></a></p></body></html>`, updatedFiles[firstSectionPath])
	assert.Equal(t, `<html><body><p><a id="note_ref_3" href="tl_notes.xhtml#tl_note_3"><sup>3</sup></a></p></body></html>`, updatedFiles[secondSectionPath])
	assert.Equal(t, `<html><body><ol>
				<li id="tl_note_1">A newly discovered note.<br/><a href="section-0001.xhtml#note_ref_1">Back to Reference</a></li>
				<li id="tl_note_2">An existing note.<br/><a href="section-0002.xhtml#note_ref_2">Back to Reference</a></li>
				<li id="tl_note_3">Another existing note.<br/><a href="section-0002.xhtml#note_ref_3">Back to Reference</a></li>
</ol></body></html>`, updatedFiles[notesFilePath])
	assert.NotContains(t, updatedFiles, "OPS/content.opf")

	rerunFiles := make(map[string]string)
	rerunCount, rerunFileExists, err := epubhandler.MoveTranslatorsNotes(
		[]string{"Text/section-0001.xhtml", "Text/section-0002.xhtml", "Text/tl_notes.xhtml"},
		"OPS",
		"",
		"OPS/content.opf",
		"",
		rerunFiles,
		createTestCaseFileHandlerFunction(updatedFiles, rerunFiles),
		func(filename string) bool {
			_, exists := updatedFiles[filename]
			return exists
		},
	)
	require.NoError(t, err)
	assert.Zero(t, rerunCount)
	assert.True(t, rerunFileExists)
	assert.Equal(t, updatedFiles[notesFilePath], rerunFiles[notesFilePath])
	assert.NotContains(t, rerunFiles, "OPS/content.opf")
}
