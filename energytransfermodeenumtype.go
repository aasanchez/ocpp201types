package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EnergyTransferModeEnumType("")

// EnergyTransferModeEnumType is the OCPP 2.0.1 enumeration
// EnergyTransferModeEnumType: "Enumeration of energy transfer modes."
//
// Part 2 says that EnergyTransferModeEnumType is used by:
// Common:ChargingNeedsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.30
// EnergyTransferModeEnumType.
type EnergyTransferModeEnumType string

// [EnergyTransferModeEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.30.
const (
	// EnergyTransferModeEnumTypeDC is "DC": "DC charging."
	EnergyTransferModeEnumTypeDC EnergyTransferModeEnumType = "DC"
	// EnergyTransferModeEnumTypeACsinglephase is "AC_single_phase": "AC
	// single phase charging according to IEC 62196."
	EnergyTransferModeEnumTypeACsinglephase EnergyTransferModeEnumType = "AC_single_phase"
	// EnergyTransferModeEnumTypeACtwophase is "AC_two_phase": "AC two phase
	// charging according to IEC 62196."
	EnergyTransferModeEnumTypeACtwophase EnergyTransferModeEnumType = "AC_two_phase"
	// EnergyTransferModeEnumTypeACthreephase is "AC_three_phase": "AC three
	// phase charging according to IEC 62196."
	EnergyTransferModeEnumTypeACthreephase EnergyTransferModeEnumType = "AC_three_phase"
)

// IsValid reports whether the value is one of the
// [EnergyTransferModeEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.30.
func (e EnergyTransferModeEnumType) IsValid() bool {
	switch e {
	case EnergyTransferModeEnumTypeDC,
		EnergyTransferModeEnumTypeACsinglephase,
		EnergyTransferModeEnumTypeACtwophase,
		EnergyTransferModeEnumTypeACthreephase:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EnergyTransferModeEnumType) String() string {
	return string(e)
}

// ParseEnergyTransferModeEnumType returns the [EnergyTransferModeEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.30. The match is case-sensitive and input is not
// trimmed. For example, ParseEnergyTransferModeEnumType("DC") returns
// EnergyTransferModeEnumTypeDC, but ParseEnergyTransferModeEnumType("dc")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     EnergyTransferModeEnumType values of section 3.30.
func ParseEnergyTransferModeEnumType(
	input string,
) (EnergyTransferModeEnumType, error) {
	return parseEnum[EnergyTransferModeEnumType](
		input,
		"EnergyTransferModeEnumType",
		"Enumerations 3.30",
	)
}
