package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = SetNetworkProfileStatusEnumType("")

// SetNetworkProfileStatusEnumType is the OCPP 2.0.1 enumeration
// SetNetworkProfileStatusEnumType: "Possible values of
// SetNetworkProfileStatus as used in SetNetworkProfileResponse."
//
// Part 2 says that SetNetworkProfileStatusEnumType is used by:
// setNetworkProfile:SetNetworkProfileResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.78
// SetNetworkProfileStatusEnumType.
type SetNetworkProfileStatusEnumType string

// [SetNetworkProfileStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.78.
const (
	// SetNetworkProfileStatusEnumTypeAccepted is "Accepted": "Setting new
	// data successful"
	SetNetworkProfileStatusEnumTypeAccepted SetNetworkProfileStatusEnumType = "Accepted"
	// SetNetworkProfileStatusEnumTypeRejected is "Rejected": "Setting new
	// data rejected"
	SetNetworkProfileStatusEnumTypeRejected SetNetworkProfileStatusEnumType = "Rejected"
	// SetNetworkProfileStatusEnumTypeFailed is "Failed": "Setting new data
	// failed"
	SetNetworkProfileStatusEnumTypeFailed SetNetworkProfileStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the
// [SetNetworkProfileStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.78.
func (s SetNetworkProfileStatusEnumType) IsValid() bool {
	switch s {
	case SetNetworkProfileStatusEnumTypeAccepted,
		SetNetworkProfileStatusEnumTypeRejected,
		SetNetworkProfileStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s SetNetworkProfileStatusEnumType) String() string {
	return string(s)
}

// ParseSetNetworkProfileStatusEnumType returns the
// [SetNetworkProfileStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.78. The match is
// case-sensitive and input is not trimmed. For example,
// ParseSetNetworkProfileStatusEnumType("Accepted") returns
// SetNetworkProfileStatusEnumTypeAccepted, but
// ParseSetNetworkProfileStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     SetNetworkProfileStatusEnumType values of section 3.78.
func ParseSetNetworkProfileStatusEnumType(
	input string,
) (SetNetworkProfileStatusEnumType, error) {
	return parseEnum[SetNetworkProfileStatusEnumType](
		input,
		"SetNetworkProfileStatusEnumType",
		"Enumerations 3.78",
	)
}
