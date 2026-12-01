package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DisplayMessageStatusEnumType("")

// DisplayMessageStatusEnumType is the OCPP 2.0.1 enumeration
// DisplayMessageStatusEnumType: "Result for a SetDisplayMessageRequest as
// used in a SetDisplayMessageResponse."
//
// Part 2 says that DisplayMessageStatusEnumType is used by:
// setDisplayMessage:SetDisplayMessageResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.29
// DisplayMessageStatusEnumType.
type DisplayMessageStatusEnumType string

// [DisplayMessageStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.29.
const (
	// DisplayMessageStatusEnumTypeAccepted is "Accepted": "Request to display
	// message accepted."
	DisplayMessageStatusEnumTypeAccepted DisplayMessageStatusEnumType = "Accepted"
	// DisplayMessageStatusEnumTypeNotSupportedMessageFormat is
	// "NotSupportedMessageFormat": "None of the formats in the given message
	// are supported."
	DisplayMessageStatusEnumTypeNotSupportedMessageFormat DisplayMessageStatusEnumType = "NotSupportedMessageFormat"
	// DisplayMessageStatusEnumTypeRejected is "Rejected": "Request cannot be
	// handled."
	DisplayMessageStatusEnumTypeRejected DisplayMessageStatusEnumType = "Rejected"
	// DisplayMessageStatusEnumTypeNotSupportedPriority is
	// "NotSupportedPriority": "The given MessagePriority not supported for
	// displaying messages by Charging Station."
	DisplayMessageStatusEnumTypeNotSupportedPriority DisplayMessageStatusEnumType = "NotSupportedPriority"
	// DisplayMessageStatusEnumTypeNotSupportedState is "NotSupportedState":
	// "The given MessageState not supported for displaying messages by
	// Charging Station."
	DisplayMessageStatusEnumTypeNotSupportedState DisplayMessageStatusEnumType = "NotSupportedState"
	// DisplayMessageStatusEnumTypeUnknownTransaction is "UnknownTransaction":
	// "Given Transaction not known/ongoing."
	DisplayMessageStatusEnumTypeUnknownTransaction DisplayMessageStatusEnumType = "UnknownTransaction"
)

// IsValid reports whether the value is one of the
// [DisplayMessageStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.29.
func (d DisplayMessageStatusEnumType) IsValid() bool {
	switch d {
	case DisplayMessageStatusEnumTypeAccepted,
		DisplayMessageStatusEnumTypeNotSupportedMessageFormat,
		DisplayMessageStatusEnumTypeRejected,
		DisplayMessageStatusEnumTypeNotSupportedPriority,
		DisplayMessageStatusEnumTypeNotSupportedState,
		DisplayMessageStatusEnumTypeUnknownTransaction:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DisplayMessageStatusEnumType) String() string {
	return string(d)
}

// ParseDisplayMessageStatusEnumType returns the
// [DisplayMessageStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.29. The match is
// case-sensitive and input is not trimmed. For example,
// ParseDisplayMessageStatusEnumType("Accepted") returns
// DisplayMessageStatusEnumTypeAccepted, but
// ParseDisplayMessageStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DisplayMessageStatusEnumType values of section 3.29.
func ParseDisplayMessageStatusEnumType(
	input string,
) (DisplayMessageStatusEnumType, error) {
	return parseEnum[DisplayMessageStatusEnumType](
		input,
		"DisplayMessageStatusEnumType",
		"Enumerations 3.29",
	)
}
