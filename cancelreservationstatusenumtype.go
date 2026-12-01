package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CancelReservationStatusEnumType("")

// CancelReservationStatusEnumType is the OCPP 2.0.1 enumeration
// CancelReservationStatusEnumType: "Status in CancelReservationResponse."
//
// Part 2 says that CancelReservationStatusEnumType is used by:
// cancelReservation:CancelReservationResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.6
// CancelReservationStatusEnumType.
type CancelReservationStatusEnumType string

// [CancelReservationStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.6.
const (
	// CancelReservationStatusEnumTypeAccepted is "Accepted": "Reservation for
	// the identifier has been canceled."
	CancelReservationStatusEnumTypeAccepted CancelReservationStatusEnumType = "Accepted"
	// CancelReservationStatusEnumTypeRejected is "Rejected": "Reservation
	// could not be canceled, because there is no reservation active for the
	// identifier."
	CancelReservationStatusEnumTypeRejected CancelReservationStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [CancelReservationStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.6.
func (c CancelReservationStatusEnumType) IsValid() bool {
	switch c {
	case CancelReservationStatusEnumTypeAccepted,
		CancelReservationStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CancelReservationStatusEnumType) String() string {
	return string(c)
}

// ParseCancelReservationStatusEnumType returns the
// [CancelReservationStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.6. The match is
// case-sensitive and input is not trimmed. For example,
// ParseCancelReservationStatusEnumType("Accepted") returns
// CancelReservationStatusEnumTypeAccepted, but
// ParseCancelReservationStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CancelReservationStatusEnumType values of section 3.6.
func ParseCancelReservationStatusEnumType(
	input string,
) (CancelReservationStatusEnumType, error) {
	return parseEnum[CancelReservationStatusEnumType](
		input,
		"CancelReservationStatusEnumType",
		"Enumerations 3.6",
	)
}
