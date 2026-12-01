package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetDisplayMessagesStatusEnumType("")

// GetDisplayMessagesStatusEnumType is the OCPP 2.0.1 enumeration
// GetDisplayMessagesStatusEnumType.
//
// Part 2 says that GetDisplayMessagesStatusEnumType is used by:
// getDisplayMessages:GetDisplayMessagesResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.39
// GetDisplayMessagesStatusEnumType.
type GetDisplayMessagesStatusEnumType string

// [GetDisplayMessagesStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.39.
const (
	// GetDisplayMessagesStatusEnumTypeAccepted is "Accepted": "Request
	// accepted, there are Display Messages found that match all the requested
	// criteria. The Charging Station will send NotifyDisplayMessagesRequest
	// messages to report the requested Display Messages."
	GetDisplayMessagesStatusEnumTypeAccepted GetDisplayMessagesStatusEnumType = "Accepted"
	// GetDisplayMessagesStatusEnumTypeUnknown is "Unknown": "No messages
	// found that match the given criteria."
	GetDisplayMessagesStatusEnumTypeUnknown GetDisplayMessagesStatusEnumType = "Unknown"
)

// IsValid reports whether the value is one of the
// [GetDisplayMessagesStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.39.
func (g GetDisplayMessagesStatusEnumType) IsValid() bool {
	switch g {
	case GetDisplayMessagesStatusEnumTypeAccepted,
		GetDisplayMessagesStatusEnumTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetDisplayMessagesStatusEnumType) String() string {
	return string(g)
}

// ParseGetDisplayMessagesStatusEnumType returns the
// [GetDisplayMessagesStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.39. The match is
// case-sensitive and input is not trimmed. For example,
// ParseGetDisplayMessagesStatusEnumType("Accepted") returns
// GetDisplayMessagesStatusEnumTypeAccepted, but
// ParseGetDisplayMessagesStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetDisplayMessagesStatusEnumType values of section 3.39.
func ParseGetDisplayMessagesStatusEnumType(
	input string,
) (GetDisplayMessagesStatusEnumType, error) {
	return parseEnum[GetDisplayMessagesStatusEnumType](
		input,
		"GetDisplayMessagesStatusEnumType",
		"Enumerations 3.39",
	)
}
