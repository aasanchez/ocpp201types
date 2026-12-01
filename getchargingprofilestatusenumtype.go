package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetChargingProfileStatusEnumType("")

// GetChargingProfileStatusEnumType is the OCPP 2.0.1 enumeration
// GetChargingProfileStatusEnumType.
//
// Part 2 says that GetChargingProfileStatusEnumType is used by:
// getChargingProfiles:GetChargingProfilesResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.38
// GetChargingProfileStatusEnumType.
type GetChargingProfileStatusEnumType string

// [GetChargingProfileStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.38.
const (
	// GetChargingProfileStatusEnumTypeAccepted is "Accepted": "Normal
	// successful completion (no errors)."
	GetChargingProfileStatusEnumTypeAccepted GetChargingProfileStatusEnumType = "Accepted"
	// GetChargingProfileStatusEnumTypeNoProfiles is "NoProfiles": "No
	// ChargingProfiles found that match the information in the
	// GetChargingProfilesRequest."
	GetChargingProfileStatusEnumTypeNoProfiles GetChargingProfileStatusEnumType = "NoProfiles"
)

// IsValid reports whether the value is one of the
// [GetChargingProfileStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.38.
func (g GetChargingProfileStatusEnumType) IsValid() bool {
	switch g {
	case GetChargingProfileStatusEnumTypeAccepted,
		GetChargingProfileStatusEnumTypeNoProfiles:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetChargingProfileStatusEnumType) String() string {
	return string(g)
}

// ParseGetChargingProfileStatusEnumType returns the
// [GetChargingProfileStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.38. The match is
// case-sensitive and input is not trimmed. For example,
// ParseGetChargingProfileStatusEnumType("Accepted") returns
// GetChargingProfileStatusEnumTypeAccepted, but
// ParseGetChargingProfileStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetChargingProfileStatusEnumType values of section 3.38.
func ParseGetChargingProfileStatusEnumType(
	input string,
) (GetChargingProfileStatusEnumType, error) {
	return parseEnum[GetChargingProfileStatusEnumType](
		input,
		"GetChargingProfileStatusEnumType",
		"Enumerations 3.38",
	)
}
