package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = SetVariableStatusEnumType("")

// SetVariableStatusEnumType is the OCPP 2.0.1 enumeration
// SetVariableStatusEnumType.
//
// Part 2 says that SetVariableStatusEnumType is used by:
// setVariables:SetVariablesResponse.SetVariableResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.79
// SetVariableStatusEnumType.
type SetVariableStatusEnumType string

// [SetVariableStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.79.
const (
	// SetVariableStatusEnumTypeAccepted is "Accepted": "Variable successfully
	// set."
	SetVariableStatusEnumTypeAccepted SetVariableStatusEnumType = "Accepted"
	// SetVariableStatusEnumTypeRejected is "Rejected": "Request is rejected."
	SetVariableStatusEnumTypeRejected SetVariableStatusEnumType = "Rejected"
	// SetVariableStatusEnumTypeUnknownComponent is "UnknownComponent":
	// "Component is not known."
	SetVariableStatusEnumTypeUnknownComponent SetVariableStatusEnumType = "UnknownComponent"
	// SetVariableStatusEnumTypeUnknownVariable is "UnknownVariable":
	// "Variable is not known."
	SetVariableStatusEnumTypeUnknownVariable SetVariableStatusEnumType = "UnknownVariable"
	// SetVariableStatusEnumTypeNotSupportedAttributeType is
	// "NotSupportedAttributeType": "The AttributeType is not supported."
	SetVariableStatusEnumTypeNotSupportedAttributeType SetVariableStatusEnumType = "NotSupportedAttributeType"
	// SetVariableStatusEnumTypeRebootRequired is "RebootRequired": "A reboot
	// is required."
	SetVariableStatusEnumTypeRebootRequired SetVariableStatusEnumType = "RebootRequired"
)

// IsValid reports whether the value is one of the [SetVariableStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.79.
func (s SetVariableStatusEnumType) IsValid() bool {
	switch s {
	case SetVariableStatusEnumTypeAccepted,
		SetVariableStatusEnumTypeRejected,
		SetVariableStatusEnumTypeUnknownComponent,
		SetVariableStatusEnumTypeUnknownVariable,
		SetVariableStatusEnumTypeNotSupportedAttributeType,
		SetVariableStatusEnumTypeRebootRequired:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s SetVariableStatusEnumType) String() string {
	return string(s)
}

// ParseSetVariableStatusEnumType returns the [SetVariableStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.79. The match is case-sensitive and input is not
// trimmed. For example, ParseSetVariableStatusEnumType("Accepted") returns
// SetVariableStatusEnumTypeAccepted, but
// ParseSetVariableStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     SetVariableStatusEnumType values of section 3.79.
func ParseSetVariableStatusEnumType(
	input string,
) (SetVariableStatusEnumType, error) {
	return parseEnum[SetVariableStatusEnumType](
		input,
		"SetVariableStatusEnumType",
		"Enumerations 3.79",
	)
}
