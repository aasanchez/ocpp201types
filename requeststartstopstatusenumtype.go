package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RequestStartStopStatusEnumType("")

// RequestStartStopStatusEnumType is the OCPP 2.0.1 enumeration
// RequestStartStopStatusEnumType: "The result of a
// RequestStartTransactionRequest or RequestStopTransactionRequest."
//
// Part 2 says that RequestStartStopStatusEnumType is used by:
// requestStartTransaction:RequestStartTransactionResponse,
// requestStopTransaction:RequestStopTransactionResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.71
// RequestStartStopStatusEnumType.
type RequestStartStopStatusEnumType string

// [RequestStartStopStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.71.
const (
	// RequestStartStopStatusEnumTypeAccepted is "Accepted": "Command will be
	// executed."
	RequestStartStopStatusEnumTypeAccepted RequestStartStopStatusEnumType = "Accepted"
	// RequestStartStopStatusEnumTypeRejected is "Rejected": "Command will not
	// be executed."
	RequestStartStopStatusEnumTypeRejected RequestStartStopStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [RequestStartStopStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.71.
func (r RequestStartStopStatusEnumType) IsValid() bool {
	switch r {
	case RequestStartStopStatusEnumTypeAccepted,
		RequestStartStopStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r RequestStartStopStatusEnumType) String() string {
	return string(r)
}

// ParseRequestStartStopStatusEnumType returns the
// [RequestStartStopStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.71. The match is
// case-sensitive and input is not trimmed. For example,
// ParseRequestStartStopStatusEnumType("Accepted") returns
// RequestStartStopStatusEnumTypeAccepted, but
// ParseRequestStartStopStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RequestStartStopStatusEnumType values of section 3.71.
func ParseRequestStartStopStatusEnumType(
	input string,
) (RequestStartStopStatusEnumType, error) {
	return parseEnum[RequestStartStopStatusEnumType](
		input,
		"RequestStartStopStatusEnumType",
		"Enumerations 3.71",
	)
}
