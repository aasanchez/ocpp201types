package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetEnumType("")

// ResetEnumType is the OCPP 2.0.1 enumeration ResetEnumType: "Type of reset
// requested."
//
// Part 2 says that ResetEnumType is used by: reset:ResetRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.74
// ResetEnumType.
type ResetEnumType string

// [ResetEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.74.
const (
	// ResetEnumTypeImmediate is "Immediate": "Immediate reset of the Charging
	// Station."
	ResetEnumTypeImmediate ResetEnumType = "Immediate"
	// ResetEnumTypeOnIdle is "OnIdle": "Delay reset until no more
	// transactions are active."
	ResetEnumTypeOnIdle ResetEnumType = "OnIdle"
)

// IsValid reports whether the value is one of the [ResetEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.74.
func (r ResetEnumType) IsValid() bool {
	switch r {
	case ResetEnumTypeImmediate,
		ResetEnumTypeOnIdle:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ResetEnumType) String() string {
	return string(r)
}

// ParseResetEnumType returns the [ResetEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.74. The match is case-sensitive and input is not trimmed. For example,
// ParseResetEnumType("Immediate") returns ResetEnumTypeImmediate, but
// ParseResetEnumType("immediate") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ResetEnumType values of section 3.74.
func ParseResetEnumType(
	input string,
) (ResetEnumType, error) {
	return parseEnum[ResetEnumType](
		input,
		"ResetEnumType",
		"Enumerations 3.74",
	)
}
