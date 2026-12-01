package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingLimitSourceEnumType("")

// ChargingLimitSourceEnumType is the OCPP 2.0.1 enumeration
// ChargingLimitSourceEnumType: "Enumeration for indicating from which source
// a charging limit originates."
//
// Part 2 says that ChargingLimitSourceEnumType is used by:
// notifyChargingLimit:NotifyChargingLimitRequest.ChargingLimitType,
// clearedChargingLimit:ClearedChargingLimitRequest,
// getChargingProfiles:GetChargingProfilesRequest.ChargingProfileCriterionType,
// reportChargingProfiles:ReportChargingProfilesRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.11
// ChargingLimitSourceEnumType.
type ChargingLimitSourceEnumType string

// [ChargingLimitSourceEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.11.
const (
	// ChargingLimitSourceEnumTypeEMS is "EMS": "Indicates that an Energy
	// Management System has sent a charging limit."
	ChargingLimitSourceEnumTypeEMS ChargingLimitSourceEnumType = "EMS"
	// ChargingLimitSourceEnumTypeOther is "Other": "Indicates that an
	// external source, not being an EMS or system operator, has sent a
	// charging limit."
	ChargingLimitSourceEnumTypeOther ChargingLimitSourceEnumType = "Other"
	// ChargingLimitSourceEnumTypeSO is "SO": "Indicates that a System
	// Operator (DSO or TSO) has sent a charging limit."
	ChargingLimitSourceEnumTypeSO ChargingLimitSourceEnumType = "SO"
	// ChargingLimitSourceEnumTypeCSO is "CSO": "Indicates that the CSO has
	// set this charging profile."
	ChargingLimitSourceEnumTypeCSO ChargingLimitSourceEnumType = "CSO"
)

// IsValid reports whether the value is one of the
// [ChargingLimitSourceEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.11.
func (c ChargingLimitSourceEnumType) IsValid() bool {
	switch c {
	case ChargingLimitSourceEnumTypeEMS,
		ChargingLimitSourceEnumTypeOther,
		ChargingLimitSourceEnumTypeSO,
		ChargingLimitSourceEnumTypeCSO:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingLimitSourceEnumType) String() string {
	return string(c)
}

// ParseChargingLimitSourceEnumType returns the [ChargingLimitSourceEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.11. The match is case-sensitive and input is not
// trimmed. For example, ParseChargingLimitSourceEnumType("EMS") returns
// ChargingLimitSourceEnumTypeEMS, but ParseChargingLimitSourceEnumType("ems")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingLimitSourceEnumType values of section 3.11.
func ParseChargingLimitSourceEnumType(
	input string,
) (ChargingLimitSourceEnumType, error) {
	return parseEnum[ChargingLimitSourceEnumType](
		input,
		"ChargingLimitSourceEnumType",
		"Enumerations 3.11",
	)
}
