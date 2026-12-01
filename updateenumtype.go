package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateEnumType("")

// UpdateEnumType is the OCPP 2.0.1 enumeration UpdateEnumType.
//
// Part 2 says that UpdateEnumType is used by:
// sendLocalList:SendLocalListRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.85
// UpdateEnumType.
type UpdateEnumType string

// [UpdateEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.85.
const (
	// UpdateEnumTypeDifferential is "Differential": "Indicates that the
	// current Local Authorization List must be updated with the values in
	// this message."
	UpdateEnumTypeDifferential UpdateEnumType = "Differential"
	// UpdateEnumTypeFull is "Full": "Indicates that the current Local
	// Authorization List must be replaced by the values in this message."
	UpdateEnumTypeFull UpdateEnumType = "Full"
)

// IsValid reports whether the value is one of the [UpdateEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.85.
func (u UpdateEnumType) IsValid() bool {
	switch u {
	case UpdateEnumTypeDifferential,
		UpdateEnumTypeFull:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UpdateEnumType) String() string {
	return string(u)
}

// ParseUpdateEnumType returns the [UpdateEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.85. The match is case-sensitive and input is not trimmed. For example,
// ParseUpdateEnumType("Differential") returns UpdateEnumTypeDifferential, but
// ParseUpdateEnumType("differential") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UpdateEnumType values of section 3.85.
func ParseUpdateEnumType(
	input string,
) (UpdateEnumType, error) {
	return parseEnum[UpdateEnumType](
		input,
		"UpdateEnumType",
		"Enumerations 3.85",
	)
}
