package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageFormatEnumType("")

// MessageFormatEnumType is the OCPP 2.0.1 enumeration MessageFormatEnumType:
// "Format of a message to be displayed on the display of the Charging
// Station."
//
// MessageFormatEnumType is used by the format field of [MessageContentType]
// (section 2.30).
//
// [NewMessageContentType] checks the rule of ASCII: the content holds only
// printable ASCII.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.51
// MessageFormatEnumType.
type MessageFormatEnumType string

// [MessageFormatEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.51.
const (
	// MessageFormatEnumTypeASCII is "ASCII": "Message content is ASCII
	// formatted, only printable ASCII allowed."
	MessageFormatEnumTypeASCII MessageFormatEnumType = "ASCII"
	// MessageFormatEnumTypeHTML is "HTML": "Message content is HTML
	// formatted."
	MessageFormatEnumTypeHTML MessageFormatEnumType = "HTML"
	// MessageFormatEnumTypeURI is "URI": "Message content is URI that
	// Charging Station should download and use to display. for example a HTML
	// page to be shown in a web-browser."
	MessageFormatEnumTypeURI MessageFormatEnumType = "URI"
	// MessageFormatEnumTypeUTF8 is "UTF8": "Message content is UTF-8
	// formatted."
	MessageFormatEnumTypeUTF8 MessageFormatEnumType = "UTF8"
)

// IsValid reports whether the value is one of the [MessageFormatEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.51.
func (m MessageFormatEnumType) IsValid() bool {
	switch m {
	case MessageFormatEnumTypeASCII,
		MessageFormatEnumTypeHTML,
		MessageFormatEnumTypeURI,
		MessageFormatEnumTypeUTF8:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageFormatEnumType) String() string {
	return string(m)
}

// ParseMessageFormatEnumType returns the [MessageFormatEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.51. The match is case-sensitive and input is not trimmed. For
// example, ParseMessageFormatEnumType("ASCII") returns
// MessageFormatEnumTypeASCII, but ParseMessageFormatEnumType("ascii") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageFormatEnumType values of section 3.51.
func ParseMessageFormatEnumType(
	input string,
) (MessageFormatEnumType, error) {
	return parseEnum[MessageFormatEnumType](
		input,
		"MessageFormatEnumType",
		"Enumerations 3.51",
	)
}
