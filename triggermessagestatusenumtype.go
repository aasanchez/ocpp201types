package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerMessageStatusEnumType("")

// TriggerMessageStatusEnumType is the OCPP 2.0.1 enumeration
// TriggerMessageStatusEnumType: "Status in TriggerMessageResponse."
//
// Part 2 says that TriggerMessageStatusEnumType is used by:
// triggerMessage:TriggerMessageResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.81
// TriggerMessageStatusEnumType.
type TriggerMessageStatusEnumType string

// [TriggerMessageStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.81.
const (
	// TriggerMessageStatusEnumTypeAccepted is "Accepted": "Requested message
	// will be sent."
	TriggerMessageStatusEnumTypeAccepted TriggerMessageStatusEnumType = "Accepted"
	// TriggerMessageStatusEnumTypeRejected is "Rejected": "Requested message
	// will not be sent."
	TriggerMessageStatusEnumTypeRejected TriggerMessageStatusEnumType = "Rejected"
	// TriggerMessageStatusEnumTypeNotImplemented is "NotImplemented":
	// "Requested message cannot be sent because it is either not implemented
	// or unknown."
	TriggerMessageStatusEnumTypeNotImplemented TriggerMessageStatusEnumType = "NotImplemented"
)

// IsValid reports whether the value is one of the
// [TriggerMessageStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.81.
func (t TriggerMessageStatusEnumType) IsValid() bool {
	switch t {
	case TriggerMessageStatusEnumTypeAccepted,
		TriggerMessageStatusEnumTypeRejected,
		TriggerMessageStatusEnumTypeNotImplemented:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TriggerMessageStatusEnumType) String() string {
	return string(t)
}

// ParseTriggerMessageStatusEnumType returns the
// [TriggerMessageStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.81. The match is
// case-sensitive and input is not trimmed. For example,
// ParseTriggerMessageStatusEnumType("Accepted") returns
// TriggerMessageStatusEnumTypeAccepted, but
// ParseTriggerMessageStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TriggerMessageStatusEnumType values of section 3.81.
func ParseTriggerMessageStatusEnumType(
	input string,
) (TriggerMessageStatusEnumType, error) {
	return parseEnum[TriggerMessageStatusEnumType](
		input,
		"TriggerMessageStatusEnumType",
		"Enumerations 3.81",
	)
}
