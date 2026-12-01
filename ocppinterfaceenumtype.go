package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OCPPInterfaceEnumType("")

// OCPPInterfaceEnumType is the OCPP 2.0.1 enumeration OCPPInterfaceEnumType:
// "Enumeration of network interfaces."
//
// Part 2 says that OCPPInterfaceEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.NetworkConnectionProfileType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.60
// OCPPInterfaceEnumType.
type OCPPInterfaceEnumType string

// [OCPPInterfaceEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.60.
const (
	// OCPPInterfaceEnumTypeWired0 is "Wired0": "Use wired connection 0"
	OCPPInterfaceEnumTypeWired0 OCPPInterfaceEnumType = "Wired0"
	// OCPPInterfaceEnumTypeWired1 is "Wired1": "Use wired connection 1"
	OCPPInterfaceEnumTypeWired1 OCPPInterfaceEnumType = "Wired1"
	// OCPPInterfaceEnumTypeWired2 is "Wired2": "Use wired connection 2"
	OCPPInterfaceEnumTypeWired2 OCPPInterfaceEnumType = "Wired2"
	// OCPPInterfaceEnumTypeWired3 is "Wired3": "Use wired connection 3"
	OCPPInterfaceEnumTypeWired3 OCPPInterfaceEnumType = "Wired3"
	// OCPPInterfaceEnumTypeWireless0 is "Wireless0": "Use wireless connection
	// 0"
	OCPPInterfaceEnumTypeWireless0 OCPPInterfaceEnumType = "Wireless0"
	// OCPPInterfaceEnumTypeWireless1 is "Wireless1": "Use wireless connection
	// 1"
	OCPPInterfaceEnumTypeWireless1 OCPPInterfaceEnumType = "Wireless1"
	// OCPPInterfaceEnumTypeWireless2 is "Wireless2": "Use wireless connection
	// 2"
	OCPPInterfaceEnumTypeWireless2 OCPPInterfaceEnumType = "Wireless2"
	// OCPPInterfaceEnumTypeWireless3 is "Wireless3": "Use wireless connection
	// 3"
	OCPPInterfaceEnumTypeWireless3 OCPPInterfaceEnumType = "Wireless3"
)

// IsValid reports whether the value is one of the [OCPPInterfaceEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.60.
func (o OCPPInterfaceEnumType) IsValid() bool {
	switch o {
	case OCPPInterfaceEnumTypeWired0,
		OCPPInterfaceEnumTypeWired1,
		OCPPInterfaceEnumTypeWired2,
		OCPPInterfaceEnumTypeWired3,
		OCPPInterfaceEnumTypeWireless0,
		OCPPInterfaceEnumTypeWireless1,
		OCPPInterfaceEnumTypeWireless2,
		OCPPInterfaceEnumTypeWireless3:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OCPPInterfaceEnumType) String() string {
	return string(o)
}

// ParseOCPPInterfaceEnumType returns the [OCPPInterfaceEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.60. The match is case-sensitive and input is not trimmed. For
// example, ParseOCPPInterfaceEnumType("Wired0") returns
// OCPPInterfaceEnumTypeWired0, but ParseOCPPInterfaceEnumType("wired0")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OCPPInterfaceEnumType values of section 3.60.
func ParseOCPPInterfaceEnumType(
	input string,
) (OCPPInterfaceEnumType, error) {
	return parseEnum[OCPPInterfaceEnumType](
		input,
		"OCPPInterfaceEnumType",
		"Enumerations 3.60",
	)
}
