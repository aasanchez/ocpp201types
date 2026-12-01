package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MonitoringBaseEnumType("")

// MonitoringBaseEnumType is the OCPP 2.0.1 enumeration
// MonitoringBaseEnumType.
//
// Part 2 says that MonitoringBaseEnumType is used by:
// setMonitoringBase:SetMonitoringBaseRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.56
// MonitoringBaseEnumType.
type MonitoringBaseEnumType string

// [MonitoringBaseEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.56.
const (
	// MonitoringBaseEnumTypeAll is "All": "Activate all pre-configured
	// monitors."
	MonitoringBaseEnumTypeAll MonitoringBaseEnumType = "All"
	// MonitoringBaseEnumTypeFactoryDefault is "FactoryDefault": "Activate the
	// default monitoring settings as recommended by the manufacturer. This is
	// a subset of all pre- configured monitors."
	MonitoringBaseEnumTypeFactoryDefault MonitoringBaseEnumType = "FactoryDefault"
	// MonitoringBaseEnumTypeHardWiredOnly is "HardWiredOnly": "Clears all
	// custom monitors and disables all pre-configured monitors."
	MonitoringBaseEnumTypeHardWiredOnly MonitoringBaseEnumType = "HardWiredOnly"
)

// IsValid reports whether the value is one of the [MonitoringBaseEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.56.
func (m MonitoringBaseEnumType) IsValid() bool {
	switch m {
	case MonitoringBaseEnumTypeAll,
		MonitoringBaseEnumTypeFactoryDefault,
		MonitoringBaseEnumTypeHardWiredOnly:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MonitoringBaseEnumType) String() string {
	return string(m)
}

// ParseMonitoringBaseEnumType returns the [MonitoringBaseEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.56. The match is case-sensitive and input is not
// trimmed. For example, ParseMonitoringBaseEnumType("All") returns
// MonitoringBaseEnumTypeAll, but ParseMonitoringBaseEnumType("all") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MonitoringBaseEnumType values of section 3.56.
func ParseMonitoringBaseEnumType(
	input string,
) (MonitoringBaseEnumType, error) {
	return parseEnum[MonitoringBaseEnumType](
		input,
		"MonitoringBaseEnumType",
		"Enumerations 3.56",
	)
}
