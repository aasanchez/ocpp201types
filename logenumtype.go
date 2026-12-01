package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = LogEnumType("")

// LogEnumType is the OCPP 2.0.1 enumeration LogEnumType.
//
// Part 2 says that LogEnumType is used by: getLog:GetLogRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.48 LogEnumType.
type LogEnumType string

// [LogEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.48.
const (
	// LogEnumTypeDiagnosticsLog is "DiagnosticsLog": "This contains the field
	// definition of a diagnostics log file"
	LogEnumTypeDiagnosticsLog LogEnumType = "DiagnosticsLog"
	// LogEnumTypeSecurityLog is "SecurityLog": "Sent by the CSMS to the
	// Charging Station to request that the Charging Station uploads the
	// security log."
	LogEnumTypeSecurityLog LogEnumType = "SecurityLog"
)

// IsValid reports whether the value is one of the [LogEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.48.
func (l LogEnumType) IsValid() bool {
	switch l {
	case LogEnumTypeDiagnosticsLog,
		LogEnumTypeSecurityLog:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l LogEnumType) String() string {
	return string(l)
}

// ParseLogEnumType returns the [LogEnumType] whose value is exactly input, as
// spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.48. The
// match is case-sensitive and input is not trimmed. For example,
// ParseLogEnumType("DiagnosticsLog") returns LogEnumTypeDiagnosticsLog, but
// ParseLogEnumType("diagnosticslog") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     LogEnumType values of section 3.48.
func ParseLogEnumType(
	input string,
) (LogEnumType, error) {
	return parseEnum[LogEnumType](
		input,
		"LogEnumType",
		"Enumerations 3.48",
	)
}
