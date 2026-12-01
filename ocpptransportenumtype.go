package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OCPPTransportEnumType("")

// OCPPTransportEnumType is the OCPP 2.0.1 enumeration OCPPTransportEnumType:
// "Enumeration of OCPP transport mechanisms. SOAP is currently not a valid
// value for OCPP 2.0."
//
// Part 2 says that OCPPTransportEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.NetworkConnectionProfileType.
//
// IsValid accepts SOAP, because the table of section 3.61 and the JSON
// schemas list it. The type that uses the value checks the sentence "SOAP is
// currently not a valid value for OCPP 2.0." where the spec states it.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.61
// OCPPTransportEnumType.
type OCPPTransportEnumType string

// [OCPPTransportEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.61.
const (
	// OCPPTransportEnumTypeJSON is "JSON": "Use JSON over WebSockets for
	// transport of OCPP PDU’s"
	OCPPTransportEnumTypeJSON OCPPTransportEnumType = "JSON"
	// OCPPTransportEnumTypeSOAP is "SOAP": "Use SOAP for transport of OCPP
	// PDU’s"
	OCPPTransportEnumTypeSOAP OCPPTransportEnumType = "SOAP"
)

// IsValid reports whether the value is one of the [OCPPTransportEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.61.
func (o OCPPTransportEnumType) IsValid() bool {
	switch o {
	case OCPPTransportEnumTypeJSON,
		OCPPTransportEnumTypeSOAP:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OCPPTransportEnumType) String() string {
	return string(o)
}

// ParseOCPPTransportEnumType returns the [OCPPTransportEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.61. The match is case-sensitive and input is not trimmed. For
// example, ParseOCPPTransportEnumType("JSON") returns
// OCPPTransportEnumTypeJSON, but ParseOCPPTransportEnumType("json") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OCPPTransportEnumType values of section 3.61.
func ParseOCPPTransportEnumType(
	input string,
) (OCPPTransportEnumType, error) {
	return parseEnum[OCPPTransportEnumType](
		input,
		"OCPPTransportEnumType",
		"Enumerations 3.61",
	)
}
