package epubcheck

const (
	invalidIdPrefix          = "Error while parsing file: value of attribute \""
	invalidAttribute         = "Error while parsing file: attribute \""
	fatalAttributeName       = `Fatal Error while parsing file: Attribute name "`
	attributeElementType     = `associated with an element type "`
	missingAttributeEquals   = "must be followed by the ' = ' character."
	missingUniqueIdentifier  = "The unique-identifier \""
	EmptyMetadataProperty    = "Error while parsing file: character content of element \""
	invalidPlayOrder         = "Error while parsing file: identical playOrder values for navPoint/navTarget/pageTarget that do not refer to same target"
	gapsInPlayOrder          = "Error while parsing file: playOrder sequence has gaps"
	duplicateIdPrefix        = "Error while parsing file: Duplicate ID \""
	invalidBlockquote        = "Error while parsing file: element \"blockquote\" incomplete;"
	missingImgAlt            = "Error while parsing file: element \"img\" missing required attribute \"alt\""
	unexpectedSectionEl      = "Error while parsing file: element \"section\" not allowed here"
	unrecognizedElementStart = "Error while parsing file: element \""
	unrecognizedElementEnd   = " not allowed here"
	emptyTitleEl             = "Error while parsing file: Element \"title\" must not be empty."
	noTitleEl                = "Warning while parsing file: The \"head\" element should have a \"title\" child element."
	mismatchedLangAttributes = "Error while parsing file: The lang and xml:lang attributes must have the same value."
)
