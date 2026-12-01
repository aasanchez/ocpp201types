package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetStatusEnumType("")

// ResetStatusEnumType is the OCPP 2.0.1 enumeration ResetStatusEnumType:
// "Result of ResetRequest."
//
// Part 2 says that ResetStatusEnumType is used by: reset:ResetResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.75
// ResetStatusEnumType.
type ResetStatusEnumType string

// [ResetStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.75.
const (
	// ResetStatusEnumTypeAccepted is "Accepted": "Command will be executed."
	ResetStatusEnumTypeAccepted ResetStatusEnumType = "Accepted"
	// ResetStatusEnumTypeRejected is "Rejected": "Command will not be
	// executed."
	ResetStatusEnumTypeRejected ResetStatusEnumType = "Rejected"
	// ResetStatusEnumTypeScheduled is "Scheduled": "Reset command is
	// scheduled, Charging Station is busy with a process that cannot be
	// interrupted at the moment. Reset will be executed when process is
	// finished."
	ResetStatusEnumTypeScheduled ResetStatusEnumType = "Scheduled"
)

// IsValid reports whether the value is one of the [ResetStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.75.
func (r ResetStatusEnumType) IsValid() bool {
	switch r {
	case ResetStatusEnumTypeAccepted,
		ResetStatusEnumTypeRejected,
		ResetStatusEnumTypeScheduled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ResetStatusEnumType) String() string {
	return string(r)
}

// ParseResetStatusEnumType returns the [ResetStatusEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.75. The match is case-sensitive and input is not trimmed. For
// example, ParseResetStatusEnumType("Accepted") returns
// ResetStatusEnumTypeAccepted, but ParseResetStatusEnumType("accepted")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ResetStatusEnumType values of section 3.75.
func ParseResetStatusEnumType(
	input string,
) (ResetStatusEnumType, error) {
	return parseEnum[ResetStatusEnumType](
		input,
		"ResetStatusEnumType",
		"Enumerations 3.75",
	)
}
