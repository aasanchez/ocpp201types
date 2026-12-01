package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageStateEnumType("")

// MessageStateEnumType is the OCPP 2.0.1 enumeration MessageStateEnumType:
// "State of the Charging Station during which a message SHALL be displayed."
//
// Part 2 says that MessageStateEnumType is used by: Common:MessageInfoType,
// getDisplayMessages:GetDisplayMessagesRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.53
// MessageStateEnumType.
type MessageStateEnumType string

// [MessageStateEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.53.
const (
	// MessageStateEnumTypeCharging is "Charging": "Message only to be shown
	// while the Charging Station is charging."
	MessageStateEnumTypeCharging MessageStateEnumType = "Charging"
	// MessageStateEnumTypeFaulted is "Faulted": "Message only to be shown
	// while the Charging Station is in faulted state."
	MessageStateEnumTypeFaulted MessageStateEnumType = "Faulted"
	// MessageStateEnumTypeIdle is "Idle": "Message only to be shown while the
	// Charging Station is idle (not charging)."
	MessageStateEnumTypeIdle MessageStateEnumType = "Idle"
	// MessageStateEnumTypeUnavailable is "Unavailable": "Message only to be
	// shown while the Charging Station is in unavailable state."
	MessageStateEnumTypeUnavailable MessageStateEnumType = "Unavailable"
)

// IsValid reports whether the value is one of the [MessageStateEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.53.
func (m MessageStateEnumType) IsValid() bool {
	switch m {
	case MessageStateEnumTypeCharging,
		MessageStateEnumTypeFaulted,
		MessageStateEnumTypeIdle,
		MessageStateEnumTypeUnavailable:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageStateEnumType) String() string {
	return string(m)
}

// ParseMessageStateEnumType returns the [MessageStateEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.53. The match is case-sensitive and input is not trimmed. For
// example, ParseMessageStateEnumType("Charging") returns
// MessageStateEnumTypeCharging, but ParseMessageStateEnumType("charging")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageStateEnumType values of section 3.53.
func ParseMessageStateEnumType(
	input string,
) (MessageStateEnumType, error) {
	return parseEnum[MessageStateEnumType](
		input,
		"MessageStateEnumType",
		"Enumerations 3.53",
	)
}
