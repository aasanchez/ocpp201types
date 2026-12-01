package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileStatusEnumType("")

// ChargingProfileStatusEnumType is the OCPP 2.0.1 enumeration
// ChargingProfileStatusEnumType: "Status returned in response to
// SetChargingProfileRequest."
//
// Part 2 says that ChargingProfileStatusEnumType is used by:
// setChargingProfile:SetChargingProfileResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.14
// ChargingProfileStatusEnumType.
type ChargingProfileStatusEnumType string

// [ChargingProfileStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.14.
const (
	// ChargingProfileStatusEnumTypeAccepted is "Accepted": "Request has been
	// accepted and will be executed."
	ChargingProfileStatusEnumTypeAccepted ChargingProfileStatusEnumType = "Accepted"
	// ChargingProfileStatusEnumTypeRejected is "Rejected": "Request has not
	// been accepted and will not be executed."
	ChargingProfileStatusEnumTypeRejected ChargingProfileStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [ChargingProfileStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.14.
func (c ChargingProfileStatusEnumType) IsValid() bool {
	switch c {
	case ChargingProfileStatusEnumTypeAccepted,
		ChargingProfileStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileStatusEnumType) String() string {
	return string(c)
}

// ParseChargingProfileStatusEnumType returns the
// [ChargingProfileStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.14. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargingProfileStatusEnumType("Accepted") returns
// ChargingProfileStatusEnumTypeAccepted, but
// ParseChargingProfileStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfileStatusEnumType values of section 3.14.
func ParseChargingProfileStatusEnumType(
	input string,
) (ChargingProfileStatusEnumType, error) {
	return parseEnum[ChargingProfileStatusEnumType](
		input,
		"ChargingProfileStatusEnumType",
		"Enumerations 3.14",
	)
}
