package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OperationalStatusEnumType("")

// OperationalStatusEnumType is the OCPP 2.0.1 enumeration
// OperationalStatusEnumType: "Requested availability change."
//
// Part 2 says that OperationalStatusEnumType is used by:
// changeAvailability:ChangeAvailabilityRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.63
// OperationalStatusEnumType.
type OperationalStatusEnumType string

// [OperationalStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.63.
const (
	// OperationalStatusEnumTypeInoperative is "Inoperative": "Charging
	// Station is not available for charging."
	OperationalStatusEnumTypeInoperative OperationalStatusEnumType = "Inoperative"
	// OperationalStatusEnumTypeOperative is "Operative": "Charging Station is
	// available for charging."
	OperationalStatusEnumTypeOperative OperationalStatusEnumType = "Operative"
)

// IsValid reports whether the value is one of the [OperationalStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.63.
func (o OperationalStatusEnumType) IsValid() bool {
	switch o {
	case OperationalStatusEnumTypeInoperative,
		OperationalStatusEnumTypeOperative:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OperationalStatusEnumType) String() string {
	return string(o)
}

// ParseOperationalStatusEnumType returns the [OperationalStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.63. The match is case-sensitive and input is not
// trimmed. For example, ParseOperationalStatusEnumType("Inoperative") returns
// OperationalStatusEnumTypeInoperative, but
// ParseOperationalStatusEnumType("inoperative") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OperationalStatusEnumType values of section 3.63.
func ParseOperationalStatusEnumType(
	input string,
) (OperationalStatusEnumType, error) {
	return parseEnum[OperationalStatusEnumType](
		input,
		"OperationalStatusEnumType",
		"Enumerations 3.63",
	)
}
