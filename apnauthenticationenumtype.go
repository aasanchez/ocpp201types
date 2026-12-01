package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = APNAuthenticationEnumType("")

// APNAuthenticationEnumType is the OCPP 2.0.1 enumeration
// APNAuthenticationEnumType.
//
// Part 2 says that APNAuthenticationEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.APNType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.1
// APNAuthenticationEnumType.
type APNAuthenticationEnumType string

// [APNAuthenticationEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.1.
const (
	// APNAuthenticationEnumTypeCHAP is "CHAP": "Use CHAP authentication"
	APNAuthenticationEnumTypeCHAP APNAuthenticationEnumType = "CHAP"
	// APNAuthenticationEnumTypeNONE is "NONE": "Use no authentication"
	APNAuthenticationEnumTypeNONE APNAuthenticationEnumType = "NONE"
	// APNAuthenticationEnumTypePAP is "PAP": "Use PAP authentication"
	APNAuthenticationEnumTypePAP APNAuthenticationEnumType = "PAP"
	// APNAuthenticationEnumTypeAUTO is "AUTO": "Sequentially try CHAP, PAP,
	// NONE."
	APNAuthenticationEnumTypeAUTO APNAuthenticationEnumType = "AUTO"
)

// IsValid reports whether the value is one of the [APNAuthenticationEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.1.
func (a APNAuthenticationEnumType) IsValid() bool {
	switch a {
	case APNAuthenticationEnumTypeCHAP,
		APNAuthenticationEnumTypeNONE,
		APNAuthenticationEnumTypePAP,
		APNAuthenticationEnumTypeAUTO:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a APNAuthenticationEnumType) String() string {
	return string(a)
}

// ParseAPNAuthenticationEnumType returns the [APNAuthenticationEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.1. The match is case-sensitive and input is not
// trimmed. For example, ParseAPNAuthenticationEnumType("CHAP") returns
// APNAuthenticationEnumTypeCHAP, but ParseAPNAuthenticationEnumType("chap")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     APNAuthenticationEnumType values of section 3.1.
func ParseAPNAuthenticationEnumType(
	input string,
) (APNAuthenticationEnumType, error) {
	return parseEnum[APNAuthenticationEnumType](
		input,
		"APNAuthenticationEnumType",
		"Enumerations 3.1",
	)
}
