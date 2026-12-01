package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessagePriorityEnumType("")

// MessagePriorityEnumType is the OCPP 2.0.1 enumeration
// MessagePriorityEnumType: "Priority with which a message should be displayed
// on a Charging Station."
//
// Part 2 says that MessagePriorityEnumType is used by:
// Common:MessageInfoType, getDisplayMessages:GetDisplayMessagesRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.52
// MessagePriorityEnumType.
type MessagePriorityEnumType string

// [MessagePriorityEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.52.
const (
	// MessagePriorityEnumTypeAlwaysFront is "AlwaysFront": "Show this message
	// always in front. Highest priority, don’t cycle with other messages.
	// When a newer message with this MessagePriority is received, this
	// message is replaced. No Charging Station own message may override this
	// message."
	MessagePriorityEnumTypeAlwaysFront MessagePriorityEnumType = "AlwaysFront"
	// MessagePriorityEnumTypeInFront is "InFront": "Show this message in
	// front of the normal cycle of messages. When more messages with this
	// priority are to be shown, they SHALL be cycled."
	MessagePriorityEnumTypeInFront MessagePriorityEnumType = "InFront"
	// MessagePriorityEnumTypeNormalCycle is "NormalCycle": "Show this message
	// in the cycle of messages."
	MessagePriorityEnumTypeNormalCycle MessagePriorityEnumType = "NormalCycle"
)

// IsValid reports whether the value is one of the [MessagePriorityEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.52.
func (m MessagePriorityEnumType) IsValid() bool {
	switch m {
	case MessagePriorityEnumTypeAlwaysFront,
		MessagePriorityEnumTypeInFront,
		MessagePriorityEnumTypeNormalCycle:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessagePriorityEnumType) String() string {
	return string(m)
}

// ParseMessagePriorityEnumType returns the [MessagePriorityEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.52. The match is case-sensitive and input is not
// trimmed. For example, ParseMessagePriorityEnumType("AlwaysFront") returns
// MessagePriorityEnumTypeAlwaysFront, but
// ParseMessagePriorityEnumType("alwaysfront") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessagePriorityEnumType values of section 3.52.
func ParseMessagePriorityEnumType(
	input string,
) (MessagePriorityEnumType, error) {
	return parseEnum[MessagePriorityEnumType](
		input,
		"MessagePriorityEnumType",
		"Enumerations 3.52",
	)
}
