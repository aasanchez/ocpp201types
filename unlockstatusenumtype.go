package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnlockStatusEnumType("")

// UnlockStatusEnumType is the OCPP 2.0.1 enumeration UnlockStatusEnumType:
// "Status in response to UnlockConnectorRequest."
//
// Part 2 says that UnlockStatusEnumType is used by:
// unlockConnector:UnlockConnectorResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.83
// UnlockStatusEnumType.
type UnlockStatusEnumType string

// [UnlockStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.83.
const (
	// UnlockStatusEnumTypeUnlocked is "Unlocked": "Connector has successfully
	// been unlocked."
	UnlockStatusEnumTypeUnlocked UnlockStatusEnumType = "Unlocked"
	// UnlockStatusEnumTypeUnlockFailed is "UnlockFailed": "Failed to unlock
	// the connector."
	UnlockStatusEnumTypeUnlockFailed UnlockStatusEnumType = "UnlockFailed"
	// UnlockStatusEnumTypeOngoingAuthorizedTransaction is
	// "OngoingAuthorizedTransaction": "The connector is not unlocked, because
	// there is still an authorized transaction ongoing."
	UnlockStatusEnumTypeOngoingAuthorizedTransaction UnlockStatusEnumType = "OngoingAuthorizedTransaction"
	// UnlockStatusEnumTypeUnknownConnector is "UnknownConnector": "The
	// specified connector is not known by the Charging Station."
	UnlockStatusEnumTypeUnknownConnector UnlockStatusEnumType = "UnknownConnector"
)

// IsValid reports whether the value is one of the [UnlockStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.83.
func (u UnlockStatusEnumType) IsValid() bool {
	switch u {
	case UnlockStatusEnumTypeUnlocked,
		UnlockStatusEnumTypeUnlockFailed,
		UnlockStatusEnumTypeOngoingAuthorizedTransaction,
		UnlockStatusEnumTypeUnknownConnector:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UnlockStatusEnumType) String() string {
	return string(u)
}

// ParseUnlockStatusEnumType returns the [UnlockStatusEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.83. The match is case-sensitive and input is not trimmed. For
// example, ParseUnlockStatusEnumType("Unlocked") returns
// UnlockStatusEnumTypeUnlocked, but ParseUnlockStatusEnumType("unlocked")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UnlockStatusEnumType values of section 3.83.
func ParseUnlockStatusEnumType(
	input string,
) (UnlockStatusEnumType, error) {
	return parseEnum[UnlockStatusEnumType](
		input,
		"UnlockStatusEnumType",
		"Enumerations 3.83",
	)
}
