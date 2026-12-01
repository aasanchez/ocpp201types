package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectorStatusEnumType("")

// ConnectorStatusEnumType is the OCPP 2.0.1 enumeration
// ConnectorStatusEnumType: "A status can be reported for the Connector of an
// EVSE of a Charging Station. States considered Operative are: Available,
// Reserved and Occupied. States considered Inoperative are: Unavailable,
// Faulted."
//
// Part 2 says that ConnectorStatusEnumType is used by:
// statusNotification:StatusNotificationRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.23
// ConnectorStatusEnumType.
type ConnectorStatusEnumType string

// [ConnectorStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.23.
const (
	// ConnectorStatusEnumTypeAvailable is "Available": "When a Connector
	// becomes available for a new User (Operative)"
	ConnectorStatusEnumTypeAvailable ConnectorStatusEnumType = "Available"
	// ConnectorStatusEnumTypeOccupied is "Occupied": "When a Connector
	// becomes occupied, so it is not available for a new EV driver.
	// (Operative)"
	ConnectorStatusEnumTypeOccupied ConnectorStatusEnumType = "Occupied"
	// ConnectorStatusEnumTypeReserved is "Reserved": "When a Connector
	// becomes reserved as a result of ReserveNow command (Operative)"
	ConnectorStatusEnumTypeReserved ConnectorStatusEnumType = "Reserved"
	// ConnectorStatusEnumTypeUnavailable is "Unavailable": "When a Connector
	// becomes unavailable as the result of a Change Availability command or
	// an event upon which the Charging Station transitions to unavailable at
	// its discretion. Upon receipt of ChangeAvailability message command, the
	// status MAY change immediately or the change MAY be scheduled. When
	// scheduled, StatusNotification SHALL be send when the availability
	// change becomes effective (Inoperative)"
	ConnectorStatusEnumTypeUnavailable ConnectorStatusEnumType = "Unavailable"
	// ConnectorStatusEnumTypeFaulted is "Faulted": "When a Connector (or the
	// EVSE or the entire Charging Station it belongs to) has reported an
	// error and is not available for energy delivery. (Inoperative)."
	ConnectorStatusEnumTypeFaulted ConnectorStatusEnumType = "Faulted"
)

// IsValid reports whether the value is one of the [ConnectorStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.23.
func (c ConnectorStatusEnumType) IsValid() bool {
	switch c {
	case ConnectorStatusEnumTypeAvailable,
		ConnectorStatusEnumTypeOccupied,
		ConnectorStatusEnumTypeReserved,
		ConnectorStatusEnumTypeUnavailable,
		ConnectorStatusEnumTypeFaulted:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectorStatusEnumType) String() string {
	return string(c)
}

// ParseConnectorStatusEnumType returns the [ConnectorStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.23. The match is case-sensitive and input is not
// trimmed. For example, ParseConnectorStatusEnumType("Available") returns
// ConnectorStatusEnumTypeAvailable, but
// ParseConnectorStatusEnumType("available") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ConnectorStatusEnumType values of section 3.23.
func ParseConnectorStatusEnumType(
	input string,
) (ConnectorStatusEnumType, error) {
	return parseEnum[ConnectorStatusEnumType](
		input,
		"ConnectorStatusEnumType",
		"Enumerations 3.23",
	)
}
