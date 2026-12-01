package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AttributeEnumType("")

// AttributeEnumType is the OCPP 2.0.1 enumeration AttributeEnumType.
//
// Part 2 says that AttributeEnumType is used by:
// Common:VariableAttributeType,
// getVariables:GetVariablesRequest.GetVariableDataType,
// getVariables:GetVariablesResponse.GetVariableResultType,
// setVariables:SetVariablesRequest.SetVariableDataType,
// setVariables:SetVariablesResponse.SetVariableResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.2
// AttributeEnumType.
type AttributeEnumType string

// [AttributeEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.2.
const (
	// AttributeEnumTypeActual is "Actual": "The actual value of the
	// variable."
	AttributeEnumTypeActual AttributeEnumType = "Actual"
	// AttributeEnumTypeTarget is "Target": "The target value for this
	// variable."
	AttributeEnumTypeTarget AttributeEnumType = "Target"
	// AttributeEnumTypeMinSet is "MinSet": "The minimal allowed value for
	// this variable"
	AttributeEnumTypeMinSet AttributeEnumType = "MinSet"
	// AttributeEnumTypeMaxSet is "MaxSet": "Thne maximum allowed value for
	// this variable"
	AttributeEnumTypeMaxSet AttributeEnumType = "MaxSet"
)

// IsValid reports whether the value is one of the [AttributeEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.2.
func (a AttributeEnumType) IsValid() bool {
	switch a {
	case AttributeEnumTypeActual,
		AttributeEnumTypeTarget,
		AttributeEnumTypeMinSet,
		AttributeEnumTypeMaxSet:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AttributeEnumType) String() string {
	return string(a)
}

// ParseAttributeEnumType returns the [AttributeEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.2. The match is case-sensitive and input is not trimmed. For
// example, ParseAttributeEnumType("Actual") returns AttributeEnumTypeActual,
// but ParseAttributeEnumType("actual") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AttributeEnumType values of section 3.2.
func ParseAttributeEnumType(
	input string,
) (AttributeEnumType, error) {
	return parseEnum[AttributeEnumType](
		input,
		"AttributeEnumType",
		"Enumerations 3.2",
	)
}
