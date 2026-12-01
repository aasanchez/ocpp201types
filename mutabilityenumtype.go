package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MutabilityEnumType("")

// MutabilityEnumType is the OCPP 2.0.1 enumeration MutabilityEnumType.
//
// Part 2 says that MutabilityEnumType is used by:
// Common:VariableAttributeType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.58
// MutabilityEnumType.
type MutabilityEnumType string

// [MutabilityEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.58.
const (
	// MutabilityEnumTypeReadOnly is "ReadOnly": "This variable is read-only."
	MutabilityEnumTypeReadOnly MutabilityEnumType = "ReadOnly"
	// MutabilityEnumTypeWriteOnly is "WriteOnly": "This variable is
	// write-only."
	MutabilityEnumTypeWriteOnly MutabilityEnumType = "WriteOnly"
	// MutabilityEnumTypeReadWrite is "ReadWrite": "This variable is
	// read-write."
	MutabilityEnumTypeReadWrite MutabilityEnumType = "ReadWrite"
)

// IsValid reports whether the value is one of the [MutabilityEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.58.
func (m MutabilityEnumType) IsValid() bool {
	switch m {
	case MutabilityEnumTypeReadOnly,
		MutabilityEnumTypeWriteOnly,
		MutabilityEnumTypeReadWrite:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MutabilityEnumType) String() string {
	return string(m)
}

// ParseMutabilityEnumType returns the [MutabilityEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.58. The match is case-sensitive and input is not trimmed. For
// example, ParseMutabilityEnumType("ReadOnly") returns
// MutabilityEnumTypeReadOnly, but ParseMutabilityEnumType("readonly") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MutabilityEnumType values of section 3.58.
func ParseMutabilityEnumType(
	input string,
) (MutabilityEnumType, error) {
	return parseEnum[MutabilityEnumType](
		input,
		"MutabilityEnumType",
		"Enumerations 3.58",
	)
}
