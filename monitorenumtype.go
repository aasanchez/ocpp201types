package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MonitorEnumType("")

// MonitorEnumType is the OCPP 2.0.1 enumeration MonitorEnumType.
//
// Part 2 says that MonitorEnumType is used by: Common:VariableMonitoringType,
// setVariableMonitoring:SetVariableMonitoringRequest.SetMonitoringDataType,
// setVariableMonitoring:SetVariableMonitoringResponse.SetMonitoringResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.55
// MonitorEnumType.
type MonitorEnumType string

// [MonitorEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.55.
const (
	// MonitorEnumTypeUpperThreshold is "UpperThreshold": "Triggers an event
	// notice when the actual value of the Variable rises above monitorValue"
	MonitorEnumTypeUpperThreshold MonitorEnumType = "UpperThreshold"
	// MonitorEnumTypeLowerThreshold is "LowerThreshold": "Triggers an event
	// notice when the actual value of the Variable drops below monitorValue."
	MonitorEnumTypeLowerThreshold MonitorEnumType = "LowerThreshold"
	// MonitorEnumTypeDelta is "Delta": "Triggers an event notice when the
	// actual value has changed more than plus or minus monitorValue since the
	// time that this monitor was set or since the last time this event notice
	// was sent, whichever was last. For variables that are not numeric, like
	// boolean, string or enumerations, a monitor of type Delta will trigger
	// an event notice whenever the variable changes, regardless of the value
	// of monitorValue."
	MonitorEnumTypeDelta MonitorEnumType = "Delta"
	// MonitorEnumTypePeriodic is "Periodic": "Triggers an event notice every
	// monitorValue seconds interval, starting from the time that this monitor
	// was set."
	MonitorEnumTypePeriodic MonitorEnumType = "Periodic"
	// MonitorEnumTypePeriodicClockAligned is "PeriodicClockAligned":
	// "Triggers an event notice every monitorValue seconds interval, starting
	// from the nearest clock-aligned interval after this monitor was set. For
	// example, a monitorValue of 900 will trigger event notices at 0, 15, 30
	// and 45 minutes after the hour, every hour."
	MonitorEnumTypePeriodicClockAligned MonitorEnumType = "PeriodicClockAligned"
)

// IsValid reports whether the value is one of the [MonitorEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.55.
func (m MonitorEnumType) IsValid() bool {
	switch m {
	case MonitorEnumTypeUpperThreshold,
		MonitorEnumTypeLowerThreshold,
		MonitorEnumTypeDelta,
		MonitorEnumTypePeriodic,
		MonitorEnumTypePeriodicClockAligned:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MonitorEnumType) String() string {
	return string(m)
}

// ParseMonitorEnumType returns the [MonitorEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.55. The match is case-sensitive and input is not trimmed. For example,
// ParseMonitorEnumType("UpperThreshold") returns
// MonitorEnumTypeUpperThreshold, but ParseMonitorEnumType("upperthreshold")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MonitorEnumType values of section 3.55.
func ParseMonitorEnumType(
	input string,
) (MonitorEnumType, error) {
	return parseEnum[MonitorEnumType](
		input,
		"MonitorEnumType",
		"Enumerations 3.55",
	)
}
