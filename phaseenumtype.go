package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PhaseEnumType("")

// PhaseEnumType is the OCPP 2.0.1 enumeration PhaseEnumType: "Phase specifies
// how a measured value is to be interpreted. Please note that not all values
// of Phase are applicable to all Measurands."
//
// Part 2 says that PhaseEnumType is used by: Common:SampledValueType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.64
// PhaseEnumType.
type PhaseEnumType string

// [PhaseEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.64.
const (
	// PhaseEnumTypeL1 is "L1": "Measured on L1"
	PhaseEnumTypeL1 PhaseEnumType = "L1"
	// PhaseEnumTypeL2 is "L2": "Measured on L2"
	PhaseEnumTypeL2 PhaseEnumType = "L2"
	// PhaseEnumTypeL3 is "L3": "Measured on L3"
	PhaseEnumTypeL3 PhaseEnumType = "L3"
	// PhaseEnumTypeN is "N": "Measured on Neutral"
	PhaseEnumTypeN PhaseEnumType = "N"
	// PhaseEnumTypeL1N is "L1-N": "Measured on L1 with respect to Neutral
	// conductor"
	PhaseEnumTypeL1N PhaseEnumType = "L1-N"
	// PhaseEnumTypeL2N is "L2-N": "Measured on L2 with respect to Neutral
	// conductor"
	PhaseEnumTypeL2N PhaseEnumType = "L2-N"
	// PhaseEnumTypeL3N is "L3-N": "Measured on L3 with respect to Neutral
	// conductor"
	PhaseEnumTypeL3N PhaseEnumType = "L3-N"
	// PhaseEnumTypeL1L2 is "L1-L2": "Measured between L1 and L2"
	PhaseEnumTypeL1L2 PhaseEnumType = "L1-L2"
	// PhaseEnumTypeL2L3 is "L2-L3": "Measured between L2 and L3"
	PhaseEnumTypeL2L3 PhaseEnumType = "L2-L3"
	// PhaseEnumTypeL3L1 is "L3-L1": "Measured between L3 and L1"
	PhaseEnumTypeL3L1 PhaseEnumType = "L3-L1"
)

// IsValid reports whether the value is one of the [PhaseEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.64.
func (p PhaseEnumType) IsValid() bool {
	switch p {
	case PhaseEnumTypeL1,
		PhaseEnumTypeL2,
		PhaseEnumTypeL3,
		PhaseEnumTypeN,
		PhaseEnumTypeL1N,
		PhaseEnumTypeL2N,
		PhaseEnumTypeL3N,
		PhaseEnumTypeL1L2,
		PhaseEnumTypeL2L3,
		PhaseEnumTypeL3L1:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PhaseEnumType) String() string {
	return string(p)
}

// ParsePhaseEnumType returns the [PhaseEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.64. The match is case-sensitive and input is not trimmed. For example,
// ParsePhaseEnumType("L1") returns PhaseEnumTypeL1, but
// ParsePhaseEnumType("l1") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PhaseEnumType values of section 3.64.
func ParsePhaseEnumType(
	input string,
) (PhaseEnumType, error) {
	return parseEnum[PhaseEnumType](
		input,
		"PhaseEnumType",
		"Enumerations 3.64",
	)
}
