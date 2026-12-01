package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChangeAvailabilityStatusEnumType("")

// ChangeAvailabilityStatusEnumType is the OCPP 2.0.1 enumeration
// ChangeAvailabilityStatusEnumType: "Status returned in response to
// ChangeAvailabilityRequest."
//
// Part 2 says that ChangeAvailabilityStatusEnumType is used by:
// changeAvailability:ChangeAvailabilityResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.10
// ChangeAvailabilityStatusEnumType.
type ChangeAvailabilityStatusEnumType string

// [ChangeAvailabilityStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.10.
const (
	// ChangeAvailabilityStatusEnumTypeAccepted is "Accepted": "Request has
	// been accepted and will be executed."
	ChangeAvailabilityStatusEnumTypeAccepted ChangeAvailabilityStatusEnumType = "Accepted"
	// ChangeAvailabilityStatusEnumTypeRejected is "Rejected": "Request has
	// not been accepted and will not be executed."
	ChangeAvailabilityStatusEnumTypeRejected ChangeAvailabilityStatusEnumType = "Rejected"
	// ChangeAvailabilityStatusEnumTypeScheduled is "Scheduled": "Request has
	// been accepted and will be executed when transaction(s) in progress have
	// finished."
	ChangeAvailabilityStatusEnumTypeScheduled ChangeAvailabilityStatusEnumType = "Scheduled"
)

// IsValid reports whether the value is one of the
// [ChangeAvailabilityStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.10.
func (c ChangeAvailabilityStatusEnumType) IsValid() bool {
	switch c {
	case ChangeAvailabilityStatusEnumTypeAccepted,
		ChangeAvailabilityStatusEnumTypeRejected,
		ChangeAvailabilityStatusEnumTypeScheduled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChangeAvailabilityStatusEnumType) String() string {
	return string(c)
}

// ParseChangeAvailabilityStatusEnumType returns the
// [ChangeAvailabilityStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.10. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChangeAvailabilityStatusEnumType("Accepted") returns
// ChangeAvailabilityStatusEnumTypeAccepted, but
// ParseChangeAvailabilityStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChangeAvailabilityStatusEnumType values of section 3.10.
func ParseChangeAvailabilityStatusEnumType(
	input string,
) (ChangeAvailabilityStatusEnumType, error) {
	return parseEnum[ChangeAvailabilityStatusEnumType](
		input,
		"ChangeAvailabilityStatusEnumType",
		"Enumerations 3.10",
	)
}
