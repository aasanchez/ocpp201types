package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = LocationEnumType("")

// LocationEnumType is the OCPP 2.0.1 enumeration LocationEnumType: "Allowable
// values of the optional "location" field of a value element."
//
// Part 2 says that LocationEnumType is used by: Common:SampledValueType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.47
// LocationEnumType.
type LocationEnumType string

// [LocationEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.47.
const (
	// LocationEnumTypeBody is "Body": "Measurement inside body of Charging
	// Station (e.g. Temperature)."
	LocationEnumTypeBody LocationEnumType = "Body"
	// LocationEnumTypeCable is "Cable": "Measurement taken from cable between
	// EV and Charging Station."
	LocationEnumTypeCable LocationEnumType = "Cable"
	// LocationEnumTypeEV is "EV": "Measurement taken by EV."
	LocationEnumTypeEV LocationEnumType = "EV"
	// LocationEnumTypeInlet is "Inlet": "For the Charging Station (evseId =
	// 0): measurement at network ("grid") inlet connection. For measurements
	// with evseId > 0, these are measurements taken at the EVSE inlet (This
	// can be useful for a DC charger)."
	LocationEnumTypeInlet LocationEnumType = "Inlet"
	// LocationEnumTypeOutlet is "Outlet": "Measurement at a Connector.
	// Default value."
	LocationEnumTypeOutlet LocationEnumType = "Outlet"
)

// IsValid reports whether the value is one of the [LocationEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.47.
func (l LocationEnumType) IsValid() bool {
	switch l {
	case LocationEnumTypeBody,
		LocationEnumTypeCable,
		LocationEnumTypeEV,
		LocationEnumTypeInlet,
		LocationEnumTypeOutlet:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l LocationEnumType) String() string {
	return string(l)
}

// ParseLocationEnumType returns the [LocationEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.47. The match is case-sensitive and input is not trimmed. For example,
// ParseLocationEnumType("Body") returns LocationEnumTypeBody, but
// ParseLocationEnumType("body") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     LocationEnumType values of section 3.47.
func ParseLocationEnumType(
	input string,
) (LocationEnumType, error) {
	return parseEnum[LocationEnumType](
		input,
		"LocationEnumType",
		"Enumerations 3.47",
	)
}
