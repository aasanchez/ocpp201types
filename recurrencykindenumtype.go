package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RecurrencyKindEnumType("")

// RecurrencyKindEnumType is the OCPP 2.0.1 enumeration
// RecurrencyKindEnumType.
//
// Part 2 says that RecurrencyKindEnumType is used by:
// Common:ChargingProfileType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.68
// RecurrencyKindEnumType.
type RecurrencyKindEnumType string

// [RecurrencyKindEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.68.
const (
	// RecurrencyKindEnumTypeDaily is "Daily": "The schedule restarts every 24
	// hours, at the same time as in the startSchedule."
	RecurrencyKindEnumTypeDaily RecurrencyKindEnumType = "Daily"
	// RecurrencyKindEnumTypeWeekly is "Weekly": "The schedule restarts every
	// 7 days, at the same time and day-of-the-week as in the startSchedule."
	RecurrencyKindEnumTypeWeekly RecurrencyKindEnumType = "Weekly"
)

// IsValid reports whether the value is one of the [RecurrencyKindEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.68.
func (r RecurrencyKindEnumType) IsValid() bool {
	switch r {
	case RecurrencyKindEnumTypeDaily,
		RecurrencyKindEnumTypeWeekly:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r RecurrencyKindEnumType) String() string {
	return string(r)
}

// ParseRecurrencyKindEnumType returns the [RecurrencyKindEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.68. The match is case-sensitive and input is not
// trimmed. For example, ParseRecurrencyKindEnumType("Daily") returns
// RecurrencyKindEnumTypeDaily, but ParseRecurrencyKindEnumType("daily")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RecurrencyKindEnumType values of section 3.68.
func ParseRecurrencyKindEnumType(
	input string,
) (RecurrencyKindEnumType, error) {
	return parseEnum[RecurrencyKindEnumType](
		input,
		"RecurrencyKindEnumType",
		"Enumerations 3.68",
	)
}
