package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileType)(nil)

const (
	// chargingProfileSection is the section of Part 2 that defines
	// ChargingProfileType.
	chargingProfileSection = "Datatypes 2.10"
	// profileStackLevelRule is the description of stackLevel in section
	// 2.10. It states the rule that the lowest level is 0.
	profileStackLevelRule = "Required. Value determining level in hierarchy " +
		"stack of profiles. Higher values have precedence over lower " +
		"values. Lowest level is 0."
	// chargingScheduleField is the spec name of the field chargingSchedule.
	chargingScheduleField = "chargingSchedule"
	// chargingScheduleType is the spec name of ChargingScheduleType.
	chargingScheduleType = "ChargingScheduleType"
	// chargingScheduleRule is the description of chargingSchedule in
	// section 2.10, with its cardinality.
	chargingScheduleRule = "Required. Schedule that contains limits for the " +
		"available power or current over time. In order to support ISO " +
		"15118 schedule negotiation, it supports at most three schedules " +
		"with associated tariff to choose from. Having multiple " +
		"chargingSchedules is only allowed for charging profiles of " +
		"purpose TxProfile in the context of an ISO 15118 charging " +
		"session. [cardinality 1..3]"
	// maxChargingSchedules is the most items chargingSchedule can hold
	// (cardinality 1..3).
	maxChargingSchedules = 3
	// oneSchedule is the most items chargingSchedule can hold when the
	// purpose is not TxProfile.
	oneSchedule = 1
)

// ChargingProfileTypeFields holds the validated fields of a
// [ChargingProfileType] (section 2.10). Build each field with its own
// constructor; [NewChargingProfileType] checks them.
type ChargingProfileTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Id of ChargingProfile."
	Id Integer
	// StackLevel is stackLevel, integer, 1..1. Spec: "Required. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0."
	StackLevel Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 1..1 (section 3.13). Spec:
	// "Required. Defines the purpose of the schedule transferred by this
	// profile"
	ChargingProfilePurpose ChargingProfilePurposeEnumType
	// ChargingProfileKind is chargingProfileKind,
	// [ChargingProfileKindEnumType], 1..1 (section 3.12). Spec: "Required.
	// Indicates the kind of schedule."
	ChargingProfileKind ChargingProfileKindEnumType
	// RecurrencyKind is recurrencyKind, [RecurrencyKindEnumType], 0..1
	// (section 3.68). Spec: "Optional. Indicates the start point of a
	// recurrence." Set it to nil to leave the field absent.
	RecurrencyKind *RecurrencyKindEnumType
	// ValidFrom is validFrom, dateTime, 0..1. Spec: "Optional. Point in
	// time at which the profile starts to be valid. If absent, the profile
	// is valid as soon as it is received by the Charging Station." Set it
	// to nil to leave the field absent.
	ValidFrom *DateTime
	// ValidTo is validTo, dateTime, 0..1. Spec: "Optional. Point in time at
	// which the profile stops to be valid. If absent, the profile is valid
	// until it is replaced by another profile." Set it to nil to leave the
	// field absent.
	ValidTo *DateTime
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. SHALL only be included when ChargingProfilePurpose is set
	// to TxProfile in a SetChargingProfileRequest. The transactionId is
	// used to match the profile to a specific transaction." Set it to nil
	// to leave the field absent.
	TransactionId *IdentifierString36
	// ChargingSchedule is chargingSchedule, [ChargingScheduleType], 1..3
	// (section 2.12). Spec: "Required. Schedule that contains limits for
	// the available power or current over time. In order to support ISO
	// 15118 schedule negotiation, it supports at most three schedules with
	// associated tariff to choose from. Having multiple chargingSchedules
	// is only allowed for charging profiles of purpose TxProfile in the
	// context of an ISO 15118 charging session."
	ChargingSchedule []ChargingScheduleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingProfileType is the OCPP 2.0.1 class ChargingProfileType: "A
// ChargingProfile consists of ChargingSchedule, describing the amount of
// power or current that can be delivered per time interval." It is used by
// RequestStartTransactionRequest, SetChargingProfileRequest and
// ReportChargingProfilesRequest.
//
// Fields: id (integer, 1..1), stackLevel (integer, 1..1),
// chargingProfilePurpose ([ChargingProfilePurposeEnumType], 1..1),
// chargingProfileKind ([ChargingProfileKindEnumType], 1..1),
// recurrencyKind ([RecurrencyKindEnumType], 0..1), validFrom (dateTime,
// 0..1), validTo (dateTime, 0..1), transactionId
// (identifierString[0..36], 0..1), chargingSchedule
// ([ChargingScheduleType], 1..3) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingProfileType{} is not valid: it has no
// chargingProfilePurpose, no chargingProfileKind and no chargingSchedule.
//
// Not checked here: the rule on transactionId, because it depends on the
// message ("in a SetChargingProfileRequest"), so the message library
// checks it; and whether a charging session uses ISO 15118, because a type
// cannot know it. Section 2.10 states no rule that links validFrom and
// validTo, or recurrencyKind and chargingProfileKind.
//
// ChargingProfileType holds a list (chargingSchedule), so == does not
// compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.10
// ChargingProfileType.
type ChargingProfileType struct {
	id                     Integer
	stackLevel             Integer
	chargingProfilePurpose ChargingProfilePurposeEnumType
	chargingProfileKind    ChargingProfileKindEnumType
	recurrencyKind         *RecurrencyKindEnumType
	validFrom              *DateTime
	validTo                *DateTime
	transactionId          *IdentifierString36
	chargingSchedule       []ChargingScheduleType
	customData             *CustomDataType
}

// NewChargingProfileType creates a new [ChargingProfileType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - StackLevel is 0 or more: "Lowest level is 0." A negative value wraps
//     [ErrInvalidValue].
//   - ChargingProfilePurpose is a [ChargingProfilePurposeEnumType] value
//     (section 3.13) and ChargingProfileKind is a
//     [ChargingProfileKindEnumType] value (section 3.12): "Required".
//   - RecurrencyKind, when set, is a [RecurrencyKindEnumType] value
//     (section 3.68).
//   - ChargingSchedule has 1 to 3 items (section 2.10, cardinality 1..3).
//     An empty list wraps [ErrEmptyValue]; more than 3 items wrap
//     [ErrInvalidValue].
//   - ChargingSchedule has more than one item only when
//     ChargingProfilePurpose is TxProfile: "Having multiple
//     chargingSchedules is only allowed for charging profiles of purpose
//     TxProfile". It wraps [ErrInvalidValue].
//   - Each item of ChargingSchedule meets the rules of
//     [ChargingScheduleType]. The Field of each error starts with
//     "chargingSchedule[i].".
//
// An empty enumeration value wraps [ErrEmptyValue]; any other value that is
// not in the enumeration wraps [ErrInvalidValue].
func NewChargingProfileType(
	fields ChargingProfileTypeFields,
) (ChargingProfileType, error) {
	err := errors.Join(
		integerRange(
			stackLevelField,
			integerType,
			profileStackLevelRule,
			chargingProfileSection,
			&fields.StackLevel,
			minStackLevel,
			integerMax,
		),
		requiredEnum(
			chargingProfilePurposeField,
			chargingProfilePurposeType,
			fields.ChargingProfilePurpose,
			"Required. Defines the purpose of the schedule transferred by "+
				"this profile",
			chargingProfileSection,
			chargingProfilePurposeSection,
		),
		requiredEnum(
			"chargingProfileKind",
			"ChargingProfileKindEnumType",
			fields.ChargingProfileKind,
			"Required. Indicates the kind of schedule.",
			chargingProfileSection,
			"Enumerations 3.12",
		),
		optionalEnum(
			"recurrencyKind",
			"RecurrencyKindEnumType",
			fields.RecurrencyKind,
			"Enumerations 3.68",
		),
		checkChargingSchedules(fields),
	)
	if err != nil {
		return ChargingProfileType{}, err
	}

	return ChargingProfileType{
		id:                     fields.Id,
		stackLevel:             fields.StackLevel,
		chargingProfilePurpose: fields.ChargingProfilePurpose,
		chargingProfileKind:    fields.ChargingProfileKind,
		recurrencyKind:         copyPointer(fields.RecurrencyKind),
		validFrom:              copyPointer(fields.ValidFrom),
		validTo:                copyPointer(fields.ValidTo),
		transactionId:          copyPointer(fields.TransactionId),
		chargingSchedule:       cloneList(fields.ChargingSchedule),
		customData:             copyPointer(fields.CustomData),
	}, nil
}

// Id returns id (section 2.10).
func (c ChargingProfileType) Id() Integer {
	return c.id
}

// StackLevel returns stackLevel (section 2.10), 0 or more.
func (c ChargingProfileType) StackLevel() Integer {
	return c.stackLevel
}

// ChargingProfilePurpose returns chargingProfilePurpose (section 2.10).
func (c ChargingProfileType) ChargingProfilePurpose() ChargingProfilePurposeEnumType {
	return c.chargingProfilePurpose
}

// ChargingProfileKind returns chargingProfileKind (section 2.10).
func (c ChargingProfileType) ChargingProfileKind() ChargingProfileKindEnumType {
	return c.chargingProfileKind
}

// RecurrencyKind returns a copy of recurrencyKind (section 2.10), or nil if
// the field is absent.
func (c ChargingProfileType) RecurrencyKind() *RecurrencyKindEnumType {
	return copyPointer(c.recurrencyKind)
}

// ValidFrom returns a copy of validFrom (section 2.10), or nil if the field
// is absent.
func (c ChargingProfileType) ValidFrom() *DateTime {
	return copyPointer(c.validFrom)
}

// ValidTo returns a copy of validTo (section 2.10), or nil if the field is
// absent.
func (c ChargingProfileType) ValidTo() *DateTime {
	return copyPointer(c.validTo)
}

// TransactionId returns a copy of transactionId (section 2.10), or nil if
// the field is absent.
func (c ChargingProfileType) TransactionId() *IdentifierString36 {
	return copyPointer(c.transactionId)
}

// ChargingSchedule returns a copy of chargingSchedule (section 2.10). A
// change to the returned slice does not change the [ChargingProfileType].
func (c ChargingProfileType) ChargingSchedule() []ChargingScheduleType {
	return slices.Clone(c.chargingSchedule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingProfileType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingProfileType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name, and a list only by its length. For example:
//
//	ChargingProfileType{id: 1, stackLevel: 0,
//	chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Absolute,
//	chargingSchedule: [1 item]}
//
// The format may change between releases; do not parse it.
func (c ChargingProfileType) String() string {
	text := newClassText("ChargingProfileType")
	text.add("id", c.id.String())
	text.add(stackLevelField, c.stackLevel.String())
	text.add(chargingProfilePurposeField, c.chargingProfilePurpose.String())
	text.add("chargingProfileKind", c.chargingProfileKind.String())
	addOptional(text, "recurrencyKind", c.recurrencyKind)
	addOptional(text, "validFrom", c.validFrom)
	addOptional(text, "validTo", c.validTo)
	addOptional(text, "transactionId", c.transactionId)
	text.list(chargingScheduleField, len(c.chargingSchedule))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// checkChargingSchedules checks chargingSchedule of section 2.10: it has 1
// to 3 items, more than one only for the purpose TxProfile, and each item
// is valid.
func checkChargingSchedules(fields ChargingProfileTypeFields) error {
	count := len(fields.ChargingSchedule)

	txProfile := ChargingProfilePurposeEnumTypeTxProfile

	var purposeErr error
	if count > oneSchedule && fields.ChargingProfilePurpose != txProfile {
		purposeErr = invalidValue(
			chargingScheduleField,
			chargingScheduleType,
			itemCount(count),
			chargingScheduleRule,
			chargingProfileSection,
		)
	}

	return errors.Join(
		itemRange(
			chargingScheduleField,
			chargingScheduleType,
			chargingScheduleRule,
			chargingProfileSection,
			count,
			maxChargingSchedules,
		),
		purposeErr,
		classItems(chargingScheduleField, fields.ChargingSchedule),
	)
}
