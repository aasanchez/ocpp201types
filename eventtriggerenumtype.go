package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EventTriggerEnumType("")

// EventTriggerEnumType is the OCPP 2.0.1 enumeration EventTriggerEnumType.
//
// Part 2 says that EventTriggerEnumType is used by:
// notifyEvent:NotifyEventRequest.EventDataType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.32
// EventTriggerEnumType.
type EventTriggerEnumType string

// [EventTriggerEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.32.
const (
	// EventTriggerEnumTypeAlerting is "Alerting": "Monitored variable has
	// passed an Lower or Upper Threshold. Also used as trigger type for a
	// HardWiredNotification."
	EventTriggerEnumTypeAlerting EventTriggerEnumType = "Alerting"
	// EventTriggerEnumTypeDelta is "Delta": "Delta Monitored Variable value
	// has changed by more than specified amount"
	EventTriggerEnumTypeDelta EventTriggerEnumType = "Delta"
	// EventTriggerEnumTypePeriodic is "Periodic": "Periodic Monitored
	// Variable has been sampled for reporting at the specified interval"
	EventTriggerEnumTypePeriodic EventTriggerEnumType = "Periodic"
)

// IsValid reports whether the value is one of the [EventTriggerEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.32.
func (e EventTriggerEnumType) IsValid() bool {
	switch e {
	case EventTriggerEnumTypeAlerting,
		EventTriggerEnumTypeDelta,
		EventTriggerEnumTypePeriodic:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EventTriggerEnumType) String() string {
	return string(e)
}

// ParseEventTriggerEnumType returns the [EventTriggerEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.32. The match is case-sensitive and input is not trimmed. For
// example, ParseEventTriggerEnumType("Alerting") returns
// EventTriggerEnumTypeAlerting, but ParseEventTriggerEnumType("alerting")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     EventTriggerEnumType values of section 3.32.
func ParseEventTriggerEnumType(
	input string,
) (EventTriggerEnumType, error) {
	return parseEnum[EventTriggerEnumType](
		input,
		"EventTriggerEnumType",
		"Enumerations 3.32",
	)
}
