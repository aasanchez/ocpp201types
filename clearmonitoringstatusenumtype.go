package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearMonitoringStatusEnumType("")

// ClearMonitoringStatusEnumType is the OCPP 2.0.1 enumeration
// ClearMonitoringStatusEnumType.
//
// Part 2 says that ClearMonitoringStatusEnumType is used by:
// Common:ClearMonitoringResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.20
// ClearMonitoringStatusEnumType.
type ClearMonitoringStatusEnumType string

// [ClearMonitoringStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.20.
const (
	// ClearMonitoringStatusEnumTypeAccepted is "Accepted": "Monitor
	// successfully cleared."
	ClearMonitoringStatusEnumTypeAccepted ClearMonitoringStatusEnumType = "Accepted"
	// ClearMonitoringStatusEnumTypeRejected is "Rejected": "Clearing of
	// monitor rejected."
	ClearMonitoringStatusEnumTypeRejected ClearMonitoringStatusEnumType = "Rejected"
	// ClearMonitoringStatusEnumTypeNotFound is "NotFound": "Monitor Id is not
	// found."
	ClearMonitoringStatusEnumTypeNotFound ClearMonitoringStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the
// [ClearMonitoringStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.20.
func (c ClearMonitoringStatusEnumType) IsValid() bool {
	switch c {
	case ClearMonitoringStatusEnumTypeAccepted,
		ClearMonitoringStatusEnumTypeRejected,
		ClearMonitoringStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearMonitoringStatusEnumType) String() string {
	return string(c)
}

// ParseClearMonitoringStatusEnumType returns the
// [ClearMonitoringStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.20. The match is
// case-sensitive and input is not trimmed. For example,
// ParseClearMonitoringStatusEnumType("Accepted") returns
// ClearMonitoringStatusEnumTypeAccepted, but
// ParseClearMonitoringStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearMonitoringStatusEnumType values of section 3.20.
func ParseClearMonitoringStatusEnumType(
	input string,
) (ClearMonitoringStatusEnumType, error) {
	return parseEnum[ClearMonitoringStatusEnumType](
		input,
		"ClearMonitoringStatusEnumType",
		"Enumerations 3.20",
	)
}
