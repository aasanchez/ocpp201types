package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingRateUnitEnumType("")

// ChargingRateUnitEnumType is the OCPP 2.0.1 enumeration
// ChargingRateUnitEnumType: "Unit in which a charging schedule is defined."
//
// Part 2 says that ChargingRateUnitEnumType is used by:
// Common:ChargingScheduleType, Common:CompositeScheduleType,
// getCompositeSchedule:GetCompositeScheduleRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.15
// ChargingRateUnitEnumType.
type ChargingRateUnitEnumType string

// [ChargingRateUnitEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.15.
const (
	// ChargingRateUnitEnumTypeW is "W": "Watts (power). This is the TOTAL
	// allowed charging power. If used for AC Charging, the phase current
	// should be calculated via: Current per phase = Power / (Line Voltage *
	// Number of Phases). The "Line Voltage" used in the calculation is not
	// the measured voltage, but the set voltage for the area (hence, 230 of
	// 110 volt). The "Number of Phases" is the numberPhases from the
	// ChargingSchedulePeriod. It is usually more convenient to use this for
	// DC charging. Note that if numberPhases in a ChargingSchedulePeriod is
	// absent, 3 SHALL be assumed."
	ChargingRateUnitEnumTypeW ChargingRateUnitEnumType = "W"
	// ChargingRateUnitEnumTypeA is "A": "Amperes (current). The amount of
	// Ampere per phase, not the sum of all phases. It is usually more
	// convenient to use this for AC charging."
	ChargingRateUnitEnumTypeA ChargingRateUnitEnumType = "A"
)

// IsValid reports whether the value is one of the [ChargingRateUnitEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.15.
func (c ChargingRateUnitEnumType) IsValid() bool {
	switch c {
	case ChargingRateUnitEnumTypeW,
		ChargingRateUnitEnumTypeA:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingRateUnitEnumType) String() string {
	return string(c)
}

// ParseChargingRateUnitEnumType returns the [ChargingRateUnitEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.15. The match is case-sensitive and input is not
// trimmed. For example, ParseChargingRateUnitEnumType("W") returns
// ChargingRateUnitEnumTypeW, but ParseChargingRateUnitEnumType("w") returns
// an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingRateUnitEnumType values of section 3.15.
func ParseChargingRateUnitEnumType(
	input string,
) (ChargingRateUnitEnumType, error) {
	return parseEnum[ChargingRateUnitEnumType](
		input,
		"ChargingRateUnitEnumType",
		"Enumerations 3.15",
	)
}
