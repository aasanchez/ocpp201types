package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfilePurposeEnumType("")

// ChargingProfilePurposeEnumType is the OCPP 2.0.1 enumeration
// ChargingProfilePurposeEnumType: "Purpose of the charging profile."
//
// Part 2 says that ChargingProfilePurposeEnumType is used by:
// Common:ChargingProfileType,
// clearChargingProfile:ClearChargingProfileRequest.ClearChargingProfileType,
// getChargingProfiles:GetChargingProfilesRequest.ChargingProfileCriterionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.13
// ChargingProfilePurposeEnumType.
type ChargingProfilePurposeEnumType string

// [ChargingProfilePurposeEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.13.
const (
	// ChargingProfilePurposeEnumTypeChargingStationExternalConstraints is
	// "ChargingStationExternalConstraints": "Additional constraints that will
	// be incorporated into a local power schedule. Only valid for a Charging
	// Station. Therefore evse.Id MUST be 0 in the SetChargingProfileRequest
	// message."
	ChargingProfilePurposeEnumTypeChargingStationExternalConstraints ChargingProfilePurposeEnumType = "ChargingStationExternalConstraints" //nolint:lll,revive // Spec name.
	// ChargingProfilePurposeEnumTypeChargingStationMaxProfile is
	// "ChargingStationMaxProfile": "Configuration for the maximum power or
	// current available for an entire Charging Station."
	ChargingProfilePurposeEnumTypeChargingStationMaxProfile ChargingProfilePurposeEnumType = "ChargingStationMaxProfile"
	// ChargingProfilePurposeEnumTypeTxDefaultProfile is "TxDefaultProfile":
	// "Default profile that can be configured in the Charging Station. When a
	// new transaction is started, this profile SHALL be used, unless it was a
	// transaction that was started by a RequestStartTransactionRequest with a
	// ChargingProfile that is accepted by the Charging Station."
	ChargingProfilePurposeEnumTypeTxDefaultProfile ChargingProfilePurposeEnumType = "TxDefaultProfile"
	// ChargingProfilePurposeEnumTypeTxProfile is "TxProfile": "Profile with
	// constraints to be imposed by the Charging Station on the current
	// transaction, or on a new transaction when this is started via a
	// RequestStartTransactionRequest with a ChargingProfile. A profile with
	// this purpose SHALL cease to be valid when the transaction terminates."
	ChargingProfilePurposeEnumTypeTxProfile ChargingProfilePurposeEnumType = "TxProfile"
)

// IsValid reports whether the value is one of the
// [ChargingProfilePurposeEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.13.
func (c ChargingProfilePurposeEnumType) IsValid() bool {
	switch c {
	case ChargingProfilePurposeEnumTypeChargingStationExternalConstraints,
		ChargingProfilePurposeEnumTypeChargingStationMaxProfile,
		ChargingProfilePurposeEnumTypeTxDefaultProfile,
		ChargingProfilePurposeEnumTypeTxProfile:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfilePurposeEnumType) String() string {
	return string(c)
}

// ParseChargingProfilePurposeEnumType returns the
// [ChargingProfilePurposeEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.13. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargingProfilePurposeEnumType("ChargingStationExternalConstraints")
// returns ChargingProfilePurposeEnumTypeChargingStationExternalConstraints,
// but
// ParseChargingProfilePurposeEnumType("chargingstationexternalconstraints")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfilePurposeEnumType values of section 3.13.
func ParseChargingProfilePurposeEnumType(
	input string,
) (ChargingProfilePurposeEnumType, error) {
	return parseEnum[ChargingProfilePurposeEnumType](
		input,
		"ChargingProfilePurposeEnumType",
		"Enumerations 3.13",
	)
}
