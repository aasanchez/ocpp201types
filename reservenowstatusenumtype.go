package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReserveNowStatusEnumType("")

// ReserveNowStatusEnumType is the OCPP 2.0.1 enumeration
// ReserveNowStatusEnumType: "Status in ReserveNowResponse."
//
// Part 2 says that ReserveNowStatusEnumType is used by:
// reserveNow:ReserveNowResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.73
// ReserveNowStatusEnumType.
type ReserveNowStatusEnumType string

// [ReserveNowStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.73.
const (
	// ReserveNowStatusEnumTypeAccepted is "Accepted": "Reservation has been
	// made."
	ReserveNowStatusEnumTypeAccepted ReserveNowStatusEnumType = "Accepted"
	// ReserveNowStatusEnumTypeFaulted is "Faulted": "Reservation has not been
	// made, because evse, connectors or specified connector are in a faulted
	// state."
	ReserveNowStatusEnumTypeFaulted ReserveNowStatusEnumType = "Faulted"
	// ReserveNowStatusEnumTypeOccupied is "Occupied": "Reservation has not
	// been made. The evse or the specified connector is occupied."
	ReserveNowStatusEnumTypeOccupied ReserveNowStatusEnumType = "Occupied"
	// ReserveNowStatusEnumTypeRejected is "Rejected": "Reservation has not
	// been made. Charging Station is not configured to accept reservations."
	ReserveNowStatusEnumTypeRejected ReserveNowStatusEnumType = "Rejected"
	// ReserveNowStatusEnumTypeUnavailable is "Unavailable": "Reservation has
	// not been made, because evse, connectors or specified connector are in
	// an unavailable state."
	ReserveNowStatusEnumTypeUnavailable ReserveNowStatusEnumType = "Unavailable"
)

// IsValid reports whether the value is one of the [ReserveNowStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.73.
func (r ReserveNowStatusEnumType) IsValid() bool {
	switch r {
	case ReserveNowStatusEnumTypeAccepted,
		ReserveNowStatusEnumTypeFaulted,
		ReserveNowStatusEnumTypeOccupied,
		ReserveNowStatusEnumTypeRejected,
		ReserveNowStatusEnumTypeUnavailable:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReserveNowStatusEnumType) String() string {
	return string(r)
}

// ParseReserveNowStatusEnumType returns the [ReserveNowStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.73. The match is case-sensitive and input is not
// trimmed. For example, ParseReserveNowStatusEnumType("Accepted") returns
// ReserveNowStatusEnumTypeAccepted, but
// ParseReserveNowStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReserveNowStatusEnumType values of section 3.73.
func ParseReserveNowStatusEnumType(
	input string,
) (ReserveNowStatusEnumType, error) {
	return parseEnum[ReserveNowStatusEnumType](
		input,
		"ReserveNowStatusEnumType",
		"Enumerations 3.73",
	)
}
