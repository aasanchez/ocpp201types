package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = SetMonitoringStatusEnumType("")

// SetMonitoringStatusEnumType is the OCPP 2.0.1 enumeration
// SetMonitoringStatusEnumType.
//
// Part 2 says that SetMonitoringStatusEnumType is used by:
// setVariableMonitoring:SetVariableMonitoringResponse.SetMonitoringResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.77
// SetMonitoringStatusEnumType.
type SetMonitoringStatusEnumType string

// [SetMonitoringStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.77.
const (
	// SetMonitoringStatusEnumTypeAccepted is "Accepted": "Monitor
	// successfully set."
	SetMonitoringStatusEnumTypeAccepted SetMonitoringStatusEnumType = "Accepted"
	// SetMonitoringStatusEnumTypeUnknownComponent is "UnknownComponent":
	// "Component is not known."
	SetMonitoringStatusEnumTypeUnknownComponent SetMonitoringStatusEnumType = "UnknownComponent"
	// SetMonitoringStatusEnumTypeUnknownVariable is "UnknownVariable":
	// "Variable is not known."
	SetMonitoringStatusEnumTypeUnknownVariable SetMonitoringStatusEnumType = "UnknownVariable"
	// SetMonitoringStatusEnumTypeUnsupportedMonitorType is
	// "UnsupportedMonitorType": "Requested monitor type is not supported."
	SetMonitoringStatusEnumTypeUnsupportedMonitorType SetMonitoringStatusEnumType = "UnsupportedMonitorType"
	// SetMonitoringStatusEnumTypeRejected is "Rejected": "Request is
	// rejected."
	SetMonitoringStatusEnumTypeRejected SetMonitoringStatusEnumType = "Rejected"
	// SetMonitoringStatusEnumTypeDuplicate is "Duplicate": "A monitor already
	// exists for the given type/severity combination."
	SetMonitoringStatusEnumTypeDuplicate SetMonitoringStatusEnumType = "Duplicate"
)

// IsValid reports whether the value is one of the
// [SetMonitoringStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.77.
func (s SetMonitoringStatusEnumType) IsValid() bool {
	switch s {
	case SetMonitoringStatusEnumTypeAccepted,
		SetMonitoringStatusEnumTypeUnknownComponent,
		SetMonitoringStatusEnumTypeUnknownVariable,
		SetMonitoringStatusEnumTypeUnsupportedMonitorType,
		SetMonitoringStatusEnumTypeRejected,
		SetMonitoringStatusEnumTypeDuplicate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s SetMonitoringStatusEnumType) String() string {
	return string(s)
}

// ParseSetMonitoringStatusEnumType returns the [SetMonitoringStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.77. The match is case-sensitive and input is not
// trimmed. For example, ParseSetMonitoringStatusEnumType("Accepted") returns
// SetMonitoringStatusEnumTypeAccepted, but
// ParseSetMonitoringStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     SetMonitoringStatusEnumType values of section 3.77.
func ParseSetMonitoringStatusEnumType(
	input string,
) (SetMonitoringStatusEnumType, error) {
	return parseEnum[SetMonitoringStatusEnumType](
		input,
		"SetMonitoringStatusEnumType",
		"Enumerations 3.77",
	)
}
