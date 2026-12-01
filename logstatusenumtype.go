package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = LogStatusEnumType("")

// LogStatusEnumType is the OCPP 2.0.1 enumeration LogStatusEnumType: "Generic
// message response status"
//
// Part 2 says that LogStatusEnumType is used by: getLog:GetLogResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.49
// LogStatusEnumType.
type LogStatusEnumType string

// [LogStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.49.
const (
	// LogStatusEnumTypeAccepted is "Accepted": "Accepted this log upload.
	// This does not mean the log file is uploaded is successfully, the
	// Charging Station will now start the log file upload."
	LogStatusEnumTypeAccepted LogStatusEnumType = "Accepted"
	// LogStatusEnumTypeRejected is "Rejected": "Log update request rejected."
	LogStatusEnumTypeRejected LogStatusEnumType = "Rejected"
	// LogStatusEnumTypeAcceptedCanceled is "AcceptedCanceled": "Accepted this
	// log upload, but in doing this has canceled an ongoing log file upload."
	LogStatusEnumTypeAcceptedCanceled LogStatusEnumType = "AcceptedCanceled"
)

// IsValid reports whether the value is one of the [LogStatusEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.49.
func (l LogStatusEnumType) IsValid() bool {
	switch l {
	case LogStatusEnumTypeAccepted,
		LogStatusEnumTypeRejected,
		LogStatusEnumTypeAcceptedCanceled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l LogStatusEnumType) String() string {
	return string(l)
}

// ParseLogStatusEnumType returns the [LogStatusEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.49. The match is case-sensitive and input is not trimmed. For
// example, ParseLogStatusEnumType("Accepted") returns
// LogStatusEnumTypeAccepted, but ParseLogStatusEnumType("accepted") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     LogStatusEnumType values of section 3.49.
func ParseLogStatusEnumType(
	input string,
) (LogStatusEnumType, error) {
	return parseEnum[LogStatusEnumType](
		input,
		"LogStatusEnumType",
		"Enumerations 3.49",
	)
}
