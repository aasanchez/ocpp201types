package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReportBaseEnumType("")

// ReportBaseEnumType is the OCPP 2.0.1 enumeration ReportBaseEnumType.
//
// Part 2 says that ReportBaseEnumType is used by:
// getBaseReport:GetBaseReportRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.70
// ReportBaseEnumType.
type ReportBaseEnumType string

// [ReportBaseEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.70.
const (
	// ReportBaseEnumTypeConfigurationInventory is "ConfigurationInventory":
	// "Required. A (configuration) report that lists all Components/Variables
	// that can be set by the operator."
	ReportBaseEnumTypeConfigurationInventory ReportBaseEnumType = "ConfigurationInventory"
	// ReportBaseEnumTypeFullInventory is "FullInventory": "Required. A (full)
	// report that lists everything except monitoring settings."
	ReportBaseEnumTypeFullInventory ReportBaseEnumType = "FullInventory"
	// ReportBaseEnumTypeSummaryInventory is "SummaryInventory": "Optional. A
	// (summary) report that lists Components/Variables relating to the
	// Charging Station’s current charging availability, and to any existing
	// problem conditions.  For the Charging Station Component: -
	// AvailabilityState. For each EVSE Component: - AvailabilityState. For
	// each Connector Component: - AvailabilityState (if known and different
	// from EVSE). For all Components in an abnormal State: - Active (Problem,
	// Tripped, Overload, Fallback) variables. - Any other diagnostically
	// relevant Variables of the Components. - Include TechCode and TechInfo
	// where available.  All monitored Component.Variables in Critical or
	// Alert state shall also be included. - Charging Stations that do not
	// have Monitoring implemented are NOT REQUIRED to include Connector
	// Availability, monitoring alerts, and MAY limit problem reporting detail
	// to just the active Problem boolean Variable."
	ReportBaseEnumTypeSummaryInventory ReportBaseEnumType = "SummaryInventory"
)

// IsValid reports whether the value is one of the [ReportBaseEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.70.
func (r ReportBaseEnumType) IsValid() bool {
	switch r {
	case ReportBaseEnumTypeConfigurationInventory,
		ReportBaseEnumTypeFullInventory,
		ReportBaseEnumTypeSummaryInventory:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReportBaseEnumType) String() string {
	return string(r)
}

// ParseReportBaseEnumType returns the [ReportBaseEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.70. The match is case-sensitive and input is not trimmed. For
// example, ParseReportBaseEnumType("ConfigurationInventory") returns
// ReportBaseEnumTypeConfigurationInventory, but
// ParseReportBaseEnumType("configurationinventory") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReportBaseEnumType values of section 3.70.
func ParseReportBaseEnumType(
	input string,
) (ReportBaseEnumType, error) {
	return parseEnum[ReportBaseEnumType](
		input,
		"ReportBaseEnumType",
		"Enumerations 3.70",
	)
}
