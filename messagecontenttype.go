package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MessageContentType)(nil)

const (
	// messageContentSection is the section of Part 2 that defines
	// MessageContentType.
	messageContentSection = "Datatypes 2.30"
	// messageFormatSection is the section of MessageFormatEnumType.
	messageFormatSection = "Enumerations 3.51"
	// messageFormatType is the spec name of MessageFormatEnumType.
	messageFormatType = "MessageFormatEnumType"
	// messageFormatRule is the description of format in section 2.30.
	messageFormatRule = "Required. Format of the message."
	// asciiContentRule is the description of the value ASCII in section
	// 3.51. It states the rule on content.
	asciiContentRule = "Message content is ASCII formatted, only " +
		"printable ASCII allowed."
	// firstPrintableASCII and lastPrintableASCII bound the printable ASCII
	// characters: the space to the tilde.
	firstPrintableASCII = ' '
	lastPrintableASCII  = '~'
)

// MessageContentTypeFields holds the validated fields of a
// [MessageContentType] (section 2.30). Build each field with its own
// constructor; [NewMessageContentType] checks them.
type MessageContentTypeFields struct {
	// Format is format, [MessageFormatEnumType], 1..1 (section 3.51).
	// Spec: "Required. Format of the message."
	Format MessageFormatEnumType
	// Language is language, string[0..8], 0..1. Spec: "Optional. Message
	// language identifier. Contains a language code as defined in
	// [RFC5646]." Set it to nil to leave the field absent.
	Language *String8
	// Content is content, string[0..512], 1..1. Spec: "Required. Message
	// contents."
	Content String512
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MessageContentType is the OCPP 2.0.1 class MessageContentType: "Contains
// message details, for a message to be displayed on a Charging Station."
//
// Fields: format ([MessageFormatEnumType], 1..1), language (string[0..8],
// 0..1), content (string[0..512], 1..1) and customData ([CustomDataType],
// 0..1).
//
// The zero value MessageContentType{} is not valid: it has no format.
//
// Do not compare two MessageContentType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.30
// MessageContentType.
type MessageContentType struct {
	format     MessageFormatEnumType
	language   *String8
	content    String512
	customData *CustomDataType
}

// NewMessageContentType creates a new [MessageContentType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Format is "Required" and is a [MessageFormatEnumType] value (sections
//     2.30 and 3.51). An empty format wraps [ErrEmptyValue]; any other
//     value wraps [ErrInvalidValue].
//   - When Format is ASCII, Content holds only printable ASCII, the
//     characters from the space to the tilde. Section 3.51: "Message
//     content is ASCII formatted, only printable ASCII allowed." The error
//     wraps ErrInvalidValue.
//
// Not checked: that Language is an RFC 5646 language code, and that Content
// is HTML or a URI when Format says so. The spec describes those values; it
// states no rule that a type library can check.
func NewMessageContentType(
	fields MessageContentTypeFields,
) (MessageContentType, error) {
	message := MessageContentType{
		format:     fields.Format,
		language:   copyPointer(fields.Language),
		content:    fields.Content,
		customData: copyPointer(fields.CustomData),
	}

	err := message.validate()
	if err != nil {
		return MessageContentType{}, err
	}

	return message, nil
}

// Format returns format (section 2.30).
func (m MessageContentType) Format() MessageFormatEnumType {
	return m.format
}

// Language returns a copy of language (section 2.30), or nil if the field is
// absent.
func (m MessageContentType) Language() *String8 {
	return copyPointer(m.language)
}

// Content returns content (section 2.30).
func (m MessageContentType) Content() String512 {
	return m.content
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MessageContentType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MessageContentType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	MessageContentType{format: UTF8, language: en, content: Welcome}
//
// The format may change between releases; do not parse it.
func (m MessageContentType) String() string {
	text := newClassText("MessageContentType")
	text.add("format", m.format.String())
	addOptional(text, "language", m.language)
	text.add("content", m.content.String())
	addOptional(text, "customData", m.customData)

	return text.String()
}

// validate reports whether the [MessageContentType] meets the rules of
// sections 2.30 and 3.51. It returns nil for every value from
// [NewMessageContentType]. For the zero value MessageContentType{}, it
// returns the *ValidationError of format, which wraps [ErrEmptyValue]. A
// constructor that takes a MessageContentType calls validate to reject the
// zero value. validate never panics.
func (m MessageContentType) validate() error {
	errs := []error{requiredEnum(
		"format",
		messageFormatType,
		m.format,
		messageFormatRule,
		messageContentSection,
		messageFormatSection,
	)}

	if m.format == MessageFormatEnumTypeASCII &&
		!isPrintableASCII(m.content.Value()) {
		errs = append(errs, invalidValue(
			"content",
			"string[0..512]",
			m.content.Value(),
			asciiContentRule,
			messageFormatSection,
		))
	}

	return errors.Join(errs...)
}

// isPrintableASCII reports whether every byte of text is a printable ASCII
// character, from the space to the tilde.
func isPrintableASCII(text string) bool {
	for index := range len(text) {
		if text[index] < firstPrintableASCII ||
			text[index] > lastPrintableASCII {
			return false
		}
	}

	return true
}
