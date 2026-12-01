package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = SendLocalListStatusEnumType("")

// SendLocalListStatusEnumType is the OCPP 2.0.1 enumeration
// SendLocalListStatusEnumType: "Type of update for SendLocalListRequest."
//
// Part 2 says that SendLocalListStatusEnumType is used by:
// sendLocalList:SendLocalListResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.76
// SendLocalListStatusEnumType.
type SendLocalListStatusEnumType string

// [SendLocalListStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.76.
const (
	// SendLocalListStatusEnumTypeAccepted is "Accepted": "Local Authorization
	// List successfully updated."
	SendLocalListStatusEnumTypeAccepted SendLocalListStatusEnumType = "Accepted"
	// SendLocalListStatusEnumTypeFailed is "Failed": "Failed to update the
	// Local Authorization List."
	SendLocalListStatusEnumTypeFailed SendLocalListStatusEnumType = "Failed"
	// SendLocalListStatusEnumTypeVersionMismatch is "VersionMismatch":
	// "Version number in the request for a differential update is less or
	// equal then version number of current list."
	SendLocalListStatusEnumTypeVersionMismatch SendLocalListStatusEnumType = "VersionMismatch"
)

// IsValid reports whether the value is one of the
// [SendLocalListStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.76.
func (s SendLocalListStatusEnumType) IsValid() bool {
	switch s {
	case SendLocalListStatusEnumTypeAccepted,
		SendLocalListStatusEnumTypeFailed,
		SendLocalListStatusEnumTypeVersionMismatch:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s SendLocalListStatusEnumType) String() string {
	return string(s)
}

// ParseSendLocalListStatusEnumType returns the [SendLocalListStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.76. The match is case-sensitive and input is not
// trimmed. For example, ParseSendLocalListStatusEnumType("Accepted") returns
// SendLocalListStatusEnumTypeAccepted, but
// ParseSendLocalListStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     SendLocalListStatusEnumType values of section 3.76.
func ParseSendLocalListStatusEnumType(
	input string,
) (SendLocalListStatusEnumType, error) {
	return parseEnum[SendLocalListStatusEnumType](
		input,
		"SendLocalListStatusEnumType",
		"Enumerations 3.76",
	)
}
