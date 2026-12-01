package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileKindEnumType("")

// ChargingProfileKindEnumType is the OCPP 2.0.1 enumeration
// ChargingProfileKindEnumType: "Kind of charging profile."
//
// Part 2 says that ChargingProfileKindEnumType is used by:
// Common:ChargingProfileType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.12
// ChargingProfileKindEnumType.
type ChargingProfileKindEnumType string

// [ChargingProfileKindEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.12.
const (
	// ChargingProfileKindEnumTypeAbsolute is "Absolute": "Schedule periods
	// are relative to a fixed point in time defined in the schedule. This
	// requires that startSchedule is set to a starting point in time."
	ChargingProfileKindEnumTypeAbsolute ChargingProfileKindEnumType = "Absolute"
	// ChargingProfileKindEnumTypeRecurring is "Recurring": "The schedule
	// restarts periodically at the first schedule period. To be most useful,
	// this requires that startSchedule is set to a starting point in time."
	ChargingProfileKindEnumTypeRecurring ChargingProfileKindEnumType = "Recurring"
	// ChargingProfileKindEnumTypeRelative is "Relative": "Charging schedule
	// periods should start when the EVSE is ready to deliver energy. i.e.
	// when the EV driver is authorized and the EV is connected. When a
	// ChargingProfile is received for a transaction that is already charging,
	// then the charging schedule periods should remain relative to the
	// PowerPathClosed moment. No value for startSchedule should be supplied."
	ChargingProfileKindEnumTypeRelative ChargingProfileKindEnumType = "Relative"
)

// IsValid reports whether the value is one of the
// [ChargingProfileKindEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.12.
func (c ChargingProfileKindEnumType) IsValid() bool {
	switch c {
	case ChargingProfileKindEnumTypeAbsolute,
		ChargingProfileKindEnumTypeRecurring,
		ChargingProfileKindEnumTypeRelative:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileKindEnumType) String() string {
	return string(c)
}

// ParseChargingProfileKindEnumType returns the [ChargingProfileKindEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.12. The match is case-sensitive and input is not
// trimmed. For example, ParseChargingProfileKindEnumType("Absolute") returns
// ChargingProfileKindEnumTypeAbsolute, but
// ParseChargingProfileKindEnumType("absolute") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfileKindEnumType values of section 3.12.
func ParseChargingProfileKindEnumType(
	input string,
) (ChargingProfileKindEnumType, error) {
	return parseEnum[ChargingProfileKindEnumType](
		input,
		"ChargingProfileKindEnumType",
		"Enumerations 3.12",
	)
}
