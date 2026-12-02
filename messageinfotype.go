package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MessageInfoType)(nil)

const (
	// messageInfoSection is the section of Part 2 that defines
	// MessageInfoType.
	messageInfoSection = "Datatypes 2.31"
	// messageInfoIdRule is the description of id in section 2.31. It
	// states the rule that id is 0 or more.
	messageInfoIdRule = "Required. Unique id within an exchange context. It " +
		"is defined within the OCPP context as a positive Integer value " +
		"(greater or equal to zero)."
	// minMessageInfoId is the smallest id that messageInfoIdRule allows.
	minMessageInfoId = 0
)

// MessageInfoTypeFields holds the validated fields of a [MessageInfoType]
// (section 2.31). Build each field with its own constructor;
// [NewMessageInfoType] checks them.
type MessageInfoTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Unique id within an
	// exchange context. It is defined within the OCPP context as a positive
	// Integer value (greater or equal to zero)."
	Id Integer
	// Priority is priority, [MessagePriorityEnumType], 1..1 (section 3.52).
	// Spec: "Required. With what priority should this message be shown"
	Priority MessagePriorityEnumType
	// State is state, [MessageStateEnumType], 0..1 (section 3.53). Spec:
	// "Optional. During what state should this message be shown. When
	// omitted this message should be shown in any state of the Charging
	// Station." Set it to nil to leave the field absent.
	State *MessageStateEnumType
	// StartDateTime is startDateTime, dateTime, 0..1. Spec: "Optional. From
	// what date-time should this message be shown. If omitted: directly."
	// Set it to nil to leave the field absent.
	StartDateTime *DateTime
	// EndDateTime is endDateTime, dateTime, 0..1. Spec: "Optional. Until
	// what date-time should this message be shown, after this date/time
	// this message SHALL be removed." Set it to nil to leave the field
	// absent.
	EndDateTime *DateTime
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. During which transaction shall this message be shown.
	// Message SHALL be removed by the Charging Station after transaction has
	// ended." Set it to nil to leave the field absent.
	TransactionId *IdentifierString36
	// Message is message, [MessageContentType], 1..1 (section 2.30). Spec:
	// "Required. Contains message details for the message to be displayed
	// on a Charging Station."
	Message MessageContentType
	// Display is display, [ComponentType], 0..1 (section 2.16). Spec:
	// "Optional. When a Charging Station has multiple Displays, this field
	// can be used to define to which Display this message belongs." Set it
	// to nil to leave the field absent.
	Display *ComponentType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MessageInfoType is the OCPP 2.0.1 class MessageInfoType: "Contains
// message details, for a message to be displayed on a Charging Station."
// It is used by SetDisplayMessageRequest and NotifyDisplayMessagesRequest.
//
// Fields: id (integer, 1..1), priority ([MessagePriorityEnumType], 1..1),
// state ([MessageStateEnumType], 0..1), startDateTime (dateTime, 0..1),
// endDateTime (dateTime, 0..1), transactionId (identifierString[0..36],
// 0..1), message ([MessageContentType], 1..1), display ([ComponentType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value MessageInfoType{} is not valid: it has no priority, and
// its message has no format.
//
// Not checked, because a type cannot know it: whether id is unique within
// its exchange context. Section 2.31 states no rule on the order of
// startDateTime and endDateTime.
//
// Do not compare two MessageInfoType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.31
// MessageInfoType.
type MessageInfoType struct {
	id            Integer
	priority      MessagePriorityEnumType
	state         *MessageStateEnumType
	startDateTime *DateTime
	endDateTime   *DateTime
	transactionId *IdentifierString36
	message       MessageContentType
	display       *ComponentType
	customData    *CustomDataType
}

// NewMessageInfoType creates a new [MessageInfoType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id is 0 or more. Section 2.31: "a positive Integer value (greater or
//     equal to zero)". A negative value wraps [ErrInvalidValue].
//   - Priority is a [MessagePriorityEnumType] value (sections 2.31 and
//     3.52): "Required".
//   - State, when set, is a [MessageStateEnumType] value (section 3.53).
//   - Message meets the rules of [MessageContentType]. The Field of each
//     error starts with "message.".
//
// An empty enumeration value wraps [ErrEmptyValue]; any other value that is
// not in the enumeration wraps [ErrInvalidValue]. Display needs no check:
// every [ComponentType] from [NewComponentType], and the zero value, is
// valid.
func NewMessageInfoType(fields MessageInfoTypeFields) (MessageInfoType, error) {
	err := errors.Join(
		integerRange(
			"id",
			integerType,
			messageInfoIdRule,
			messageInfoSection,
			&fields.Id,
			minMessageInfoId,
			integerMax,
		),
		requiredEnum(
			"priority",
			"MessagePriorityEnumType",
			fields.Priority,
			"Required. With what priority should this message be shown",
			messageInfoSection,
			"Enumerations 3.52",
		),
		optionalEnum(
			"state",
			"MessageStateEnumType",
			fields.State,
			"Enumerations 3.53",
		),
		inField("message", fields.Message.validate()),
	)
	if err != nil {
		return MessageInfoType{}, err
	}

	return MessageInfoType{
		id:            fields.Id,
		priority:      fields.Priority,
		state:         copyPointer(fields.State),
		startDateTime: copyPointer(fields.StartDateTime),
		endDateTime:   copyPointer(fields.EndDateTime),
		transactionId: copyPointer(fields.TransactionId),
		message:       fields.Message,
		display:       copyPointer(fields.Display),
		customData:    copyPointer(fields.CustomData),
	}, nil
}

// Id returns id (section 2.31), 0 or more.
func (m MessageInfoType) Id() Integer {
	return m.id
}

// Priority returns priority (section 2.31).
func (m MessageInfoType) Priority() MessagePriorityEnumType {
	return m.priority
}

// State returns a copy of state (section 2.31), or nil if the field is
// absent.
func (m MessageInfoType) State() *MessageStateEnumType {
	return copyPointer(m.state)
}

// StartDateTime returns a copy of startDateTime (section 2.31), or nil if
// the field is absent.
func (m MessageInfoType) StartDateTime() *DateTime {
	return copyPointer(m.startDateTime)
}

// EndDateTime returns a copy of endDateTime (section 2.31), or nil if the
// field is absent.
func (m MessageInfoType) EndDateTime() *DateTime {
	return copyPointer(m.endDateTime)
}

// TransactionId returns a copy of transactionId (section 2.31), or nil if
// the field is absent.
func (m MessageInfoType) TransactionId() *IdentifierString36 {
	return copyPointer(m.transactionId)
}

// Message returns message (section 2.31).
func (m MessageInfoType) Message() MessageContentType {
	return m.message
}

// Display returns a copy of display (section 2.31), or nil if the field is
// absent.
func (m MessageInfoType) Display() *ComponentType {
	return copyPointer(m.display)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MessageInfoType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MessageInfoType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	MessageInfoType{id: 1, priority: NormalCycle,
//	message: MessageContentType{format: UTF8, content: Welcome}}
//
// The format may change between releases; do not parse it.
func (m MessageInfoType) String() string {
	text := newClassText("MessageInfoType")
	text.add("id", m.id.String())
	text.add("priority", m.priority.String())
	addOptional(text, "state", m.state)
	addOptional(text, "startDateTime", m.startDateTime)
	addOptional(text, "endDateTime", m.endDateTime)
	addOptional(text, "transactionId", m.transactionId)
	text.add("message", m.message.String())
	addOptional(text, "display", m.display)
	addOptional(text, "customData", m.customData)

	return text.String()
}
