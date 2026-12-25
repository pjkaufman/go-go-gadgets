//go:build unit

package epubcheck_test

import (
	"fmt"
	"testing"

	_ "embed"

	epubcheck "github.com/pjkaufman/go-go-gadgets/epub-lint/internal/epub-check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type handleValidationErrorTestCase struct {
	opfFolder, ncxFilename, opfFilename, epubTitle, epubLang string
	validationErrors                                         epubcheck.ValidationErrors
	expectedErrorState                                       epubcheck.ValidationErrors
	expectedFileState, validFilesToInitialContent            map[string]string // filename to content
	basenameToFilePaths                                      map[string][]string
	spineOrder                                               []string
}

var (
	//go:embed testdata/opf-15/remove-properties.opf
	opfRemovePropertiesOriginal string
	//go:embed testdata/opf-15/remove-properties_updated.opf
	opfRemovePropertiesExpected string
	//go:embed testdata/opf-14/add-properties.opf
	opfAddPropertiesOriginal string
	//go:embed testdata/opf-14/add-properties_updated.opf
	opfAddPropertiesExpected string
	//go:embed testdata/ncx-1/no-identifier.opf
	opfNoIdentifierOriginal string
	//go:embed testdata/ncx-1/no-identifier_updated.opf
	opfNoIdentifierExpected string
	//go:embed testdata/ncx-1/uuid-identifier.ncx
	ncxUuidIdentifier string
	//go:embed testdata/ncx-1/number-identifier.opf
	opfNumberIdentifierOriginal string
	//go:embed testdata/ncx-1/number-identifier_updated.opf
	opfNumberIdentifierExpected string
	//go:embed testdata/opf-30/missing-unique-identifier.opf
	opfMissingUniqueIdentifierOriginal string
	//go:embed testdata/opf-30/missing-unique-identifier_updated.opf
	opfMissingUniqueIdentifierExpected string
	//go:embed testdata/rsc-5/invalid-id.html
	htmlInvalidIdOriginal string
	//go:embed testdata/rsc-5/invalid-id_updated.html
	htmlInvalidIdExpected string
	//go:embed testdata/rsc-5/invalid-id.opf
	opfInvalidIdOriginal string
	//go:embed testdata/rsc-5/invalid-id_updated.opf
	opfInvalidIdExpected string
	//go:embed testdata/rsc-5/duplicate-ids.html
	htmlDuplicateIdsOriginal string
	//go:embed testdata/rsc-5/duplicate-ids_updated.html
	htmlDuplicateIdsExpected string
	//go:embed testdata/rsc-5/missing-image-alt.html
	htmlMissingImageAltOriginal string
	//go:embed testdata/rsc-5/missing-image-alt_updated.html
	htmlMissingImageAltExpected string
	//go:embed testdata/rsc-5/fixable-blockquote.html
	htmlFixableBlockquoteOriginal string
	//go:embed testdata/rsc-5/fixable-blockquote_updated.html
	htmlFixableBlockquoteExpected string
	//go:embed testdata/rsc-5/empty-title.html
	htmlEmptyTitleElOriginal string
	//go:embed testdata/rsc-5/empty-title_updated.html
	htmlEmptyTitleElExpected string
	//go:embed testdata/rsc-5/duplicate-play-order.ncx
	ncxDuplicatePlayOrderOriginal string
	//go:embed testdata/rsc-5/duplicate-play-order_updated.ncx
	ncxDuplicatePlayOrderExpected string
	//go:embed testdata/rsc-5/empty-elements.opf
	opfEmptyElementsOriginal string
	//go:embed testdata/rsc-5/empty-elements_updated.opf
	opfEmptyElementsExpected string
	//go:embed testdata/rsc-5/invalid-manifest-attribute.opf
	opfInvalidManifestAttributeOriginal string
	//go:embed testdata/rsc-5/invalid-manifest-attribute_updated.opf
	opfInvalidManifestAttributeExpected string
	//go:embed testdata/rsc-12/not-found-link.xhtml
	xhtmlNotFoundLinkOriginal string
	//go:embed testdata/rsc-12/not-found-link_updated.xhtml
	xhtmlNotFoundLinkExpected string
	//go:embed testdata/rsc-12/not-found-link.ncx
	ncxNotFoundLinkOriginal string
	//go:embed testdata/rsc-12/not-found-link_updated.ncx
	ncxNotFoundLinkExpected string
	//go:embed testdata/rsc-17/no-title.html
	htmlNotTitleOriginal string
	//go:embed testdata/rsc-17/no-title_updated.html
	htmlNoTitleExpected string
	//go:embed testdata/general/toc.ncx
	generalNcxOriginal string
	//go:embed testdata/general/toc_updated.ncx
	generalNcxExpected string
	//go:embed testdata/general/file.html
	generalHtmlOriginal string
	//go:embed testdata/general/file_updated.html
	generalHtmlExpected string
	//go:embed testdata/general/content.opf
	generalOpfOriginal string
	//go:embed testdata/general/content_updated.opf
	generalOpfExpected string
	//go:embed testdata/general/blockquote-img.html
	blockquoteImgHtmlOriginal string
	//go:embed testdata/general/blockquote-img_updated.html
	blockquoteImgHtmlExpected string
	//go:embed testdata/htm-4/incomplete-doctype.html
	incompleteDoctypeHtmlOriginal string
	//go:embed testdata/htm-4/incomplete-doctype_updated.html
	incompleteDoctypeHtmlExpected string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-base.html
	htmlFileReferencedDoesNotExistBaseOriginal string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-replaced_updated.html
	htmlFileReferencedDoesNotExistReplacedExpected string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-removed_updated.html
	htmlFileReferencedDoesNotExistRemovedExpected string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-single-script.html
	htmlFileReferencedDoesNotExistSingleScriptOriginal string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-single-script_updated.html
	htmlFileReferencedDoesNotExistSingleScriptExpected string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-double-script.html
	htmlFileReferencedDoesNotExistDoubleScriptOriginal string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-double-script_updated.html
	htmlFileReferencedDoesNotExistDoubleScriptExpected string
	//go:embed testdata/rsc-7/file-referenced-does-not-exist-double-script-single_updated.html
	htmlFileReferencedDoesNotExistDoubleScriptSingleUpdateExpected string
	//go:embed testdata/rsc-7/manifest.opf
	opfScriptRemovedOriginal string
	//go:embed testdata/rsc-7/manifest_updated.opf
	opfScriptRemovedExpected string
	//go:embed testdata/opf-96/hidden-nav.opf
	opfHiddenNavOriginal string
	//go:embed testdata/opf-96/hidden-nav_updated.opf
	opfHiddenNavExpected string
	//go:embed testdata/nav-11/out-of-order-nav.xhtml
	xhtmlOutOfOrderNavOriginal string
	//go:embed testdata/nav-11/out-of-order-nav_updated.xhtml
	xhtmlOutOfOrderNavExpected string
	//go:embed testdata/rsc-5/mismatched-lang.xhtml
	htmlMismatchedLanguagesOriginal string
	//go:embed testdata/rsc-5/mismatched-lang_updated.xhtml
	htmlMismatchedLanguagesExpected string
)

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

var handleValidationErrorTestCases = map[string]handleValidationErrorTestCase{
	"OPF 14: Adding properties to different files should work without issue": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfAddPropertiesExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "svg" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0004.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0005.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0006.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0007.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0008.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "svg" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0004.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0005.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0006.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0007.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0008.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfAddPropertiesOriginal,
		},
	},
	"OPF 15: Removing properties from different files should work without issue": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfRemovePropertiesExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0001.html",
					Message:  `The property "svg" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0004.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0005.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0006.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0007.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0008.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0001.html",
					Message:  `The property "svg" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0003.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0004.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0005.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0006.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0007.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0008.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfRemovePropertiesOriginal,
		},
	},
	"OPF 30: When the unique-identifier property does not match any existing identifiers, add the unique identifier to the first identifier without an id": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfMissingUniqueIdentifierExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-030",
					FilePath: "OOPS/content.opf",
					Message:  `The unique-identifier "BookId" was not found`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-030",
					FilePath: "OOPS/content.opf",
					Message:  `The unique-identifier "BookId" was not found`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfMissingUniqueIdentifierOriginal,
		},
	},
	"OPF 96: When there is a nav file that is unreachable in the OPF, it should have `linear=\"no\" removed": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfHiddenNavExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-096",
					FilePath: "OOPS/content.opf",
					Message:  `Non-linear content must be reachable, but found no hyperlink to "OEBPS/Text/nav.xhtml"`,
					Location: &epubcheck.Position{
						Line:   44,
						Column: 97,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "OPF-096",
					FilePath: "OOPS/content.opf",
					Message:  `Non-linear content must be reachable, but found no hyperlink to "OEBPS/Text/nav.xhtml"`,
					Location: &epubcheck.Position{
						Line:   44,
						Column: 97,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfHiddenNavOriginal,
		},
	},
	"NAV 11: When there is a discrepancy between the nav toc order and the OPF spine order, the nav toc should be updated to reflect the spine order": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/nav.xhtml": xhtmlOutOfOrderNavExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NAV-011",
					FilePath: "OPS/Text/nav.xhtml",
					Message:  `"toc" nav must be in reading order; link target "OEBPS/Text/section-0002.html" is before the previous link’s target in spine order.`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NAV-011",
					FilePath: "OPS/Text/nav.xhtml",
					Message:  `"toc" nav must be in reading order; link target "OEBPS/Text/section-0002.html" is before the previous link’s target in spine order.`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/nav.xhtml": xhtmlOutOfOrderNavOriginal,
		},
		spineOrder: []string{
			"Text/CoverPage.html",
			"Text/section-0001.html",
			"Text/section-0002.html",
			"Text/section-0003.html",
			"Text/section-0004.html",
			"Text/section-0005.html",
			"Text/section-0006.html",
			"Text/section-0007.html",
			"Text/section-0008.html",
			"Text/section-0009.html",
			"Text/section-0010.html",
			"Text/section-0011.html",
			"Text/section-0012.html",
			"Text/section-0013.html",
			"Text/section-0014.html",
			"Text/section-0015.html",
			"Text/section-0016.html",
			"Text/section-0017.html",
			"Text/section-0018.html",
			"Text/section-0019.html",
			"Text/section-0020.html",
			"Text/section-0021.html",
			"Text/section-0022.html",
			"Text/section-0023.html",
			"Text/section-0024.html",
			"Text/section-0025.html",
			"Text/section-0026.html",
			"Text/section-0027.html",
			"Text/section-0028.html",
			"Text/section-0029.html",
			"Text/nav.xhtml",
		},
	},
	"NCX 1: When no identifier is present in the OPF, add the one from the NCX file": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfNoIdentifierExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("").`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("").`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfNoIdentifierOriginal,
			"OPS/toc.ncx":     ncxUuidIdentifier,
		},
	},
	"NCX 1: When an identifier is present in the OPF and differs from the one in the NCX, add the one from the NCX file": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfNumberIdentifierExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("1234").`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("1234").`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfNumberIdentifierOriginal,
			"OPS/toc.ncx":     ncxUuidIdentifier,
		},
	},
	"RSC 5: When there is an invalid id in a html/xhtml file it should get fixed": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/chapter1.html": htmlInvalidIdExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/chapter1.html",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 40,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/chapter1.html",
					Message:  `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 40,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/chapter1.html": htmlInvalidIdOriginal,
		},
	},
	"RSC 5: When there is an invalid id in an opf file it should get fixed": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfInvalidIdExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "idref" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   77,
						Column: 29,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 21,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "idref" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   77,
						Column: 29,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 21,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfInvalidIdOriginal,
		},
	},
	"RSC 5: When there are duplicate ids in a file, they should be updated accordingly": {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/prologue.html": htmlDuplicateIdsExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/prologue.html",
					Message:  `Error while parsing file: Duplicate ID "line"`,
					Location: &epubcheck.Position{
						Line:   17,
						Column: 41,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/prologue.html",
					Message:  `Error while parsing file: Duplicate ID "auto_bookmark_toc_9"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 29,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/prologue.html",
					Message:  `Error while parsing file: Duplicate ID "line"`,
					Location: &epubcheck.Position{
						Line:   17,
						Column: 41,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/prologue.html",
					Message:  `Error while parsing file: Duplicate ID "auto_bookmark_toc_9"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 29,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/prologue.html": htmlDuplicateIdsOriginal,
		},
	},
	`RSC 5: When an image is missing its "alt" attribute, an empty one should be added`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/frontmatter.html": htmlMissingImageAltExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/frontmatter.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 29,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/frontmatter.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 28,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/frontmatter.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 29,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/frontmatter.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 28,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/frontmatter.html": htmlMissingImageAltOriginal,
		},
	},
	"RSC 5: When an unrecognized element is followed by expected-element details, convert it to escaped text": {
		expectedFileState: map[string]string{
			"chapter.html": `<p class="calibre6"><strong class="calibre4">"Divine Talismans! &lt;Seal&gt; the evil away!"</strong></p>`,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  unrecognizedElementErrorMessage,
					Location: &epubcheck.Position{
						Line:   1,
						Column: 71,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  unrecognizedElementErrorMessage,
					Location: &epubcheck.Position{
						Line:   1,
						Column: 71,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"chapter.html": `<p class="calibre6"><strong class="calibre4">"Divine Talismans! <Seal> the evil away!"</Seal></strong></p>`,
		},
	},
	"RSC 5: When multiple unrecognized elements are nested, convert all tags to escaped text": {
		expectedFileState: map[string]string{
			"chapter.html": `<p class="calibre6">"&lt;Sing&gt; Arondight! &lt;Dance&gt; Tunas!"</p>`,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  `Error while parsing file: element "Sing_" not allowed here; expected text or an element from another namespace`,
					Location: &epubcheck.Position{Line: 1, Column: 28},
				},
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  `Error while parsing file: element "Dance_" not allowed here; expected text or an element from another namespace`,
					Location: &epubcheck.Position{Line: 1, Column: 48},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  `Error while parsing file: element "Sing_" not allowed here; expected text or an element from another namespace`,
					Location: &epubcheck.Position{Line: 1, Column: 28},
				},
				{
					Code:     "RSC-005",
					FilePath: "chapter.html",
					Message:  `Error while parsing file: element "Dance_" not allowed here; expected text or an element from another namespace`,
					Location: &epubcheck.Position{Line: 1, Column: 48},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"chapter.html": `<p class="calibre6">"<Sing_> Arondight! <Dance_> Tunas!"</Dance_></Sing_></p>`,
		},
	},
	"RSC 16: When an attribute name is missing an equals sign, convert the element to escaped text": {
		expectedFileState: map[string]string{
			"OEBPS/Text/chapter-15.xhtml": `    <p class="class2">&lt;COMPASS STONE&gt; By channeling the user's mana into it, the Compass Stone will always point to them. If the user is in trouble, it glows red to inform others of the danger.</p>`,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-016",
					FilePath: "OEBPS/Text/chapter-15.xhtml",
					Message:  `Fatal Error while parsing file: Attribute name "STONE" associated with an element type "COMPASS" must be followed by the ' = ' character.`,
					Location: &epubcheck.Position{Line: 1, Column: 37},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-016",
					FilePath: "OEBPS/Text/chapter-15.xhtml",
					Message:  `Fatal Error while parsing file: Attribute name "STONE" associated with an element type "COMPASS" must be followed by the ' = ' character.`,
					Location: &epubcheck.Position{Line: 1, Column: 37},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OEBPS/Text/chapter-15.xhtml": `    <p class="class2"><COMPASS STONE> By channeling the user's mana into it, the Compass Stone will always point to them. If the user is in trouble, it glows red to inform others of the danger.</p>`,
		},
	},
	"RSC 16: When an invalid element has a closing tag, remove it after converting its opening tag": {
		expectedFileState: map[string]string{
			"chapter.xhtml": `<p>&lt;BLADE OF'POWER&gt;Strike!</p>`,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-016",
					FilePath: "chapter.xhtml",
					Message:  `Fatal Error while parsing file: Attribute name "OF_POWER" associated with an element type "BLADE" must be followed by the ' = ' character.`,
					Location: &epubcheck.Position{Line: 1, Column: 15},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-016",
					FilePath: "chapter.xhtml",
					Message:  `Fatal Error while parsing file: Attribute name "OF_POWER" associated with an element type "BLADE" must be followed by the ' = ' character.`,
					Location: &epubcheck.Position{Line: 1, Column: 15},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"chapter.xhtml": `<p><BLADE OF_POWER>Strike!</BLADE></p>`,
		},
	},
	`RSC 5: When a blockquote fails to be parsed, if the blockquote ends in a closing span element, a self-closing tag, or just text, then it should be updated to have a paragraph tag inserted at the start and end`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/content.html": htmlFixableBlockquoteExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 58,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 51,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 60,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 58,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   15,
						Column: 51,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/content.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 60,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/content.html": htmlFixableBlockquoteOriginal,
		},
	},
	`RSC 5: When a play order is found to be identical/incorrect, the play order should be updated to be back in order`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/toc.ncx": ncxDuplicatePlayOrderExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					Message:  `Error while parsing file: identical playOrder values for navPoint/navTarget/pageTarget that do not refer to same target`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					Message:  `Error while parsing file: identical playOrder values for navPoint/navTarget/pageTarget that do not refer to same target`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/toc.ncx": ncxDuplicatePlayOrderOriginal,
		},
	},
	`RSC 5: When an OPF element is empty it should be removed and all errors on the same line should be removed`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfEmptyElementsExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: character content of element "dc:identifier"`,
					Location: &epubcheck.Position{
						Line:   7,
						Column: 36,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: character content of element "dc:creator"`,
					Location: &epubcheck.Position{
						Line:   12,
						Column: 45,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   12,
						Column: 32,
					},
				},
				{
					Code:     "RSC-999",
					FilePath: "OPS/content.opf",
					Message:  `Some error here..."`,
					Location: &epubcheck.Position{
						Line:   50,
						Column: 35,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-999",
					FilePath: "OPS/content.opf",
					Message:  `Some error here..."`,
					Location: &epubcheck.Position{
						Line:   50,
						Column: 35,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfEmptyElementsOriginal,
		},
	},
	`RSC 5: When an OPF manifest element has an invalid property, it should be moved over to a meta attribute that refines it`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.opf": opfInvalidManifestAttributeExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   12,
						Column: 31,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   11,
						Column: 31,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   12,
						Column: 31,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   11,
						Column: 31,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.opf": opfInvalidManifestAttributeOriginal,
		},
	},
	`RSC 5: When a file has an empty title and there is a header, it should have the title pulled from the first header present`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/nav.xhtml": htmlEmptyTitleElExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/nav.xhtml",
					Message:  `Error while parsing file: Element "title" must not be empty.`,
					Location: &epubcheck.Position{
						Line:   6,
						Column: 10,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/nav.xhtml",
					Message:  `Error while parsing file: Element "title" must not be empty.`,
					Location: &epubcheck.Position{
						Line:   6,
						Column: 10,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/nav.xhtml": htmlEmptyTitleElOriginal,
		},
	},
	// (2,180): Error while parsing file: The lang and xml:lang attributes must have the same value.
	`RSC 5: When there is a file with mismatched langs, it gets properly updated when an epub language is present`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/file.xhtml": htmlMismatchedLanguagesExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/file.xhtml",
					Message:  `Error while parsing file: The lang and xml:lang attributes must have the same value.`,
					Location: &epubcheck.Position{
						Line:   2,
						Column: 180,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/file.xhtml",
					Message:  `Error while parsing file: The lang and xml:lang attributes must have the same value.`,
					Location: &epubcheck.Position{
						Line:   2,
						Column: 180,
					},
				},
			},
		},
		epubLang: "en",
		validFilesToInitialContent: map[string]string{
			"OPS/file.xhtml": htmlMismatchedLanguagesOriginal,
		},
	},
	`RSC 5: When there is a file with mismatched langs, it doesn't get updated when an epub language is not present`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/file.xhtml",
					Message:  `Error while parsing file: The lang and xml:lang attributes must have the same value.`,
					Location: &epubcheck.Position{
						Line:   2,
						Column: 180,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/file.xhtml",
					Message:  `Error while parsing file: The lang and xml:lang attributes must have the same value.`,
					Location: &epubcheck.Position{
						Line:   2,
						Column: 180,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/file.xhtml": htmlMismatchedLanguagesOriginal,
		},
	},
	`RSC 12: When a link in an xhtml/html file does not resolve to an existing location, if it has an id, remove the id from the end of the link`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/content.xhtml": xhtmlNotFoundLinkExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-012",
					FilePath: "OPS/content.xhtml",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   19,
						Column: 24,
					},
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/content.xhtml",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 27,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-012",
					FilePath: "OPS/content.xhtml",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   19,
						Column: 24,
					},
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/content.xhtml",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 27,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/content.xhtml": xhtmlNotFoundLinkOriginal,
		},
	},
	`RSC 12: When a link in an ncx file does not resolve to an existing location, if it has an id, remove the id from the end of the link`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/toc.ncx": ncxNotFoundLinkExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   35,
						Column: 45,
					},
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   23,
						Column: 49,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   35,
						Column: 45,
					},
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   23,
						Column: 49,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/toc.ncx": ncxNotFoundLinkOriginal,
		},
	},
	`RSC 17: When a head element is missing the title element and it has a heading element, the title added should be the first heading element's text`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/nav.xhtml": htmlNoTitleExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-017",
					FilePath: "OPS/nav.xhtml",
					Message:  `Warning while parsing file: The "head" element should have a "title" child element.`,
					Location: &epubcheck.Position{
						Line:   4,
						Column: 9,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-017",
					FilePath: "OPS/nav.xhtml",
					Message:  `Warning while parsing file: The "head" element should have a "title" child element.`,
					Location: &epubcheck.Position{
						Line:   4,
						Column: 9,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/nav.xhtml": htmlNotTitleOriginal,
		},
	},
	`When multiple rules are at play across multiple files, the correct updates are made`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/toc.ncx":        generalNcxExpected,
			"OPS/content.opf":    generalOpfExpected,
			"OPS/Text/file.html": generalHtmlExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: character content of element "dc:identifier"`,
					Location: &epubcheck.Position{
						Line:   6,
						Column: 36,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "idref" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   78,
						Column: 26,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 20,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   11,
						Column: 31,
					},
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0002.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0001.html",
					Message:  `The property "svg" should not be declared in the OPF file.`,
				},
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("").`,
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   41,
						Column: 49,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   13,
						Column: 35,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					Message:  `Error while parsing file: identical playOrder values for navPoint/navTarget/pageTarget that do not refer to same target`,
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/Text/file.html",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   45,
						Column: 27,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 28,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   36,
						Column: 59,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   18,
						Column: 90,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: Duplicate ID "line"`,
					Location: &epubcheck.Position{
						Line:   17,
						Column: 41,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: Duplicate ID "auto_bookmark_toc_9"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 29,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "idref" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   78,
						Column: 26,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   16,
						Column: 20,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/content.opf",
					Message:  `Error while parsing file: attribute "opf:role"`,
					Location: &epubcheck.Position{
						Line:   11,
						Column: 31,
					},
				},
				{
					Code:     "OPF-014",
					FilePath: "OPS/section-0002.html",
					Message:  `The property "scripted" should be declared in the OPF file.`,
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/section-0001.html",
					Message:  `The property "svg" should not be declared in the OPF file.`,
				},
				{
					Code:     "NCX-001",
					FilePath: "OPS/toc.ncx",
					Message:  `NCX identifier ("urn:uuid:1da9fa05e-dd8b-4be3-85ab-455656cc14f2") does not match OPF identifier ("").`,
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/toc.ncx",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   41,
						Column: 49,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   13,
						Column: 35,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/toc.ncx",
					Message:  `Error while parsing file: identical playOrder values for navPoint/navTarget/pageTarget that do not refer to same target`,
				},
				{
					Code:     "RSC-012",
					FilePath: "OPS/Text/file.html",
					Message:  `Error resolving the link`,
					Location: &epubcheck.Position{
						Line:   45,
						Column: 27,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 28,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   36,
						Column: 59,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					// The error is the one for epub 3, but it should be fine handling it the same as an epub 2 one since epub 2 is more restrictive
					Message: `Error while parsing file: value of attribute "id" is invalid; must be a string matching the regular expression "[^\s]+"`,
					Location: &epubcheck.Position{
						Line:   18,
						Column: 90,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: Duplicate ID "line"`,
					Location: &epubcheck.Position{
						Line:   17,
						Column: 41,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: Duplicate ID "auto_bookmark_toc_9"`,
					Location: &epubcheck.Position{
						Line:   14,
						Column: 29,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/toc.ncx":        generalNcxOriginal,
			"OPS/content.opf":    generalOpfOriginal,
			"OPS/Text/file.html": generalHtmlOriginal,
		},
	},
	`When an image without an alt is inside of an invalid blockquote, both issues should be fixed without breaking the HTML`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": blockquoteImgHtmlExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 50,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 37,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "blockquote" incomplete;`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 50,
					},
				},
				{
					Code:     "RSC-005",
					FilePath: "OPS/Text/file.html",
					Message:  `Error while parsing file: element "img" missing required attribute "alt"`,
					Location: &epubcheck.Position{
						Line:   39,
						Column: 37,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/file.html": blockquoteImgHtmlOriginal,
		},
	},
	`HTM 4: When a html file is missing part of the DOCTYPE, it gets the value properly updated`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{"OPS/Text/content.html": incompleteDoctypeHtmlExpected},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "HTM-004",
					FilePath: "OPS/Text/content.html",
					Message:  `Irregular DOCTYPE: found "", expected "<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">".`,
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "HTM-004",
					FilePath: "OPS/Text/content.html",
					Message:  `Irregular DOCTYPE: found "", expected "<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">".`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/content.html": incompleteDoctypeHtmlOriginal,
		},
	},
	`RSC 7: When the NCX file references a file that does not exist, it will be ignored as that could mess up the table of contents`: {
		opfFolder:         "OPS",
		opfFilename:       "OPS/content.opf",
		ncxFilename:       "OPS/toc.ncx",
		expectedFileState: map[string]string{},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/toc.ncx",
					Message:  `Referenced resource "OEBPS/Text/File.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   6,
						Column: 36,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/toc.ncx",
					Message:  `Referenced resource "OEBPS/Text/File.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   6,
						Column: 36,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{}, // leave blank since it will throw an error if an attempt to access this happens
	},
	`RSC 7: When an html file references a file that does not exist and there is a matching file basename in the EPUB, update the link to the matching basename`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistReplacedExpected,
		},
		basenameToFilePaths: map[string][]string{
			"files.html": {"OPS/Text/files.html"},
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/files.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   10,
						Column: 29,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/files.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   10,
						Column: 29,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistBaseOriginal,
		},
	},
	`RSC 7: When an html file references a file that does not exist and there is no matching file basename in the EPUB, remove the link`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistRemovedExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/files.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   10,
						Column: 29,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/files.html" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   10,
						Column: 29,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistBaseOriginal,
		},
	},
	`RSC 7: When an html file references a script that does not exist, there is no matching file basename in the EPUB, and it is the only script tag in the file, remove the script and create a message for removing the scripted attribute for the OPF entry`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistSingleScriptExpected,
			"OPS/content.opf":    opfScriptRemovedExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   8,
						Column: 25,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   8,
						Column: 25,
					},
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/Text/file.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistSingleScriptOriginal,
			"OPS/content.opf":    opfScriptRemovedOriginal,
		},
	},
	`RSC 7: When an html file references 2 scripts that do not exist, there are no matching file basenames in the EPUB, and they are the only script tags in the file, remove the scripts and create a message for removing the scripted attribute for the OPF entry`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistDoubleScriptExpected,
			"OPS/content.opf":    opfScriptRemovedExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script2.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   9,
						Column: 26,
					},
				},
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   8,
						Column: 25,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script2.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   9,
						Column: 26,
					},
				},
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   8,
						Column: 25,
					},
				},
				{
					Code:     "OPF-015",
					FilePath: "OPS/Text/file.html",
					Message:  `The property "scripted" should not be declared in the OPF file.`,
				},
			},
		},
		validFilesToInitialContent: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistDoubleScriptOriginal,
			"OPS/content.opf":    opfScriptRemovedOriginal,
		},
	},
	`RSC 7: When an html file references 2 scripts with 1 not existing and there is no matching file basename in the EPUB, remove the script and do not create a message for removing the scripted attribute for the OPF entry`: {
		opfFolder:   "OPS",
		opfFilename: "OPS/content.opf",
		ncxFilename: "OPS/toc.ncx",
		expectedFileState: map[string]string{
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistDoubleScriptSingleUpdateExpected,
		},
		validationErrors: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script2.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   9,
						Column: 26,
					},
				},
			},
		},
		expectedErrorState: epubcheck.ValidationErrors{
			ValidationIssues: []epubcheck.ValidationError{
				{
					Code:     "RSC-007",
					FilePath: "OPS/Text/file.html",
					Message:  `Referenced resource "OPS/Text/script2.js" could not be found in the EPUB.`,
					Location: &epubcheck.Position{
						Line:   9,
						Column: 26,
					},
				},
			},
		},
		validFilesToInitialContent: map[string]string{ // this should throw an error if it even tries to update/read in the OPF file
			"OPS/Text/file.html": htmlFileReferencedDoesNotExistDoubleScriptOriginal,
		},
	},
}

const unrecognizedElementErrorMessage = `Error while parsing file: element "Seal" not allowed here; expected the element end-tag, text, element "a", "abbr", "area", "audio", "b", "bdi", "bdo", "br", "button", "canvas", "cite", "code", "data", "datalist", "del", "dfn", "em", "embed", "epub:switch", "i", "iframe", "img", "input", "ins", "kbd", "label", "link", "map", "mark", "meta", "meter", "ns1:math", "ns2:svg", "object", "output", "picture", "progress", "q", "ruby", "s", "samp", "script", "select", "slot", "small", "span", "strong", "sub", "sup", "template", "textarea", "time", "u", "var", "video" or "wbr" (with xmlns:ns1="http://www.w3.org/1998/Math/MathML" xmlns:ns2="http://www.w3.org/2000/svg") or an element from another namespace`

func TestHandleValidationErrors(t *testing.T) {
	t.Parallel()

	for name, tc := range handleValidationErrorTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var nameToUpdatedFileContents = map[string]string{}
			if tc.basenameToFilePaths == nil {
				tc.basenameToFilePaths = map[string][]string{}
			}

			err := epubcheck.HandleValidationErrors(tc.opfFolder, tc.ncxFilename, tc.opfFilename, tc.epubTitle, tc.epubLang, nameToUpdatedFileContents, tc.basenameToFilePaths, &tc.validationErrors, createTestCaseFileHandlerFunction(tc.validFilesToInitialContent, nameToUpdatedFileContents), tc.spineOrder)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedErrorState, tc.validationErrors)

			for name, expectedContents := range tc.expectedFileState {
				actualContents, ok := nameToUpdatedFileContents[name]
				assert.True(t, ok, "expected file %q to be updated, but it was not", name)
				assert.Equal(t, expectedContents, actualContents, "expected file contents for %q did not match actual contents", name)
			}
		})
	}
}
