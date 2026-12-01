package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingStateEnumType("")

// ChargingStateEnumType is the OCPP 2.0.1 enumeration ChargingStateEnumType:
// "The state of the charging process."
//
// Part 2 says that ChargingStateEnumType is used by:
// transactionEvent:TransactionEventRequest.TransactionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.16
// ChargingStateEnumType.
type ChargingStateEnumType string

// [ChargingStateEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.16.
const (
	// ChargingStateEnumTypeCharging is "Charging": "The contactor of the
	// Connector is closed and energy is flowing to between EVSE and EV."
	ChargingStateEnumTypeCharging ChargingStateEnumType = "Charging"
	// ChargingStateEnumTypeEVConnected is "EVConnected": "There is a
	// connection between EV and EVSE, in case the protocol used between EV
	// and the Charging Station can detect a connection, the protocol needs to
	// detect this for the state to become active. The connection can either
	// be wired or wireless."
	ChargingStateEnumTypeEVConnected ChargingStateEnumType = "EVConnected"
	// ChargingStateEnumTypeSuspendedEV is "SuspendedEV": "When the EV is
	// connected to the EVSE and the EVSE is offering energy but the EV is not
	// taking any energy."
	ChargingStateEnumTypeSuspendedEV ChargingStateEnumType = "SuspendedEV"
	// ChargingStateEnumTypeSuspendedEVSE is "SuspendedEVSE": "When the EV is
	// connected to the EVSE but the EVSE is not offering energy to the EV,
	// e.g. due to a smart charging restriction, local supply power
	// constraints, or when charging has stopped because of the authorization
	// status in the response to a transactionEventRequest indicating that
	// charging is not allowed etc."
	ChargingStateEnumTypeSuspendedEVSE ChargingStateEnumType = "SuspendedEVSE"
	// ChargingStateEnumTypeIdle is "Idle": "There is no connection between EV
	// and EVSE."
	ChargingStateEnumTypeIdle ChargingStateEnumType = "Idle"
)

// IsValid reports whether the value is one of the [ChargingStateEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.16.
func (c ChargingStateEnumType) IsValid() bool {
	switch c {
	case ChargingStateEnumTypeCharging,
		ChargingStateEnumTypeEVConnected,
		ChargingStateEnumTypeSuspendedEV,
		ChargingStateEnumTypeSuspendedEVSE,
		ChargingStateEnumTypeIdle:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingStateEnumType) String() string {
	return string(c)
}

// ParseChargingStateEnumType returns the [ChargingStateEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.16. The match is case-sensitive and input is not trimmed. For
// example, ParseChargingStateEnumType("Charging") returns
// ChargingStateEnumTypeCharging, but ParseChargingStateEnumType("charging")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingStateEnumType values of section 3.16.
func ParseChargingStateEnumType(
	input string,
) (ChargingStateEnumType, error) {
	return parseEnum[ChargingStateEnumType](
		input,
		"ChargingStateEnumType",
		"Enumerations 3.16",
	)
}
