package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearChargingProfileType)(nil)

// ClearChargingProfileTypeFields holds the validated fields of a
// [ClearChargingProfileType] (section 2.14). Build each field with its own
// constructor; [NewClearChargingProfileType] checks them.
type ClearChargingProfileTypeFields struct {
	// EvseId is evseId, integer, 0..1. Spec: "Optional. Specifies the id of
	// the EVSE for which to clear charging profiles. An evseId of zero (0)
	// specifies the charging profile for the overall Charging Station.
	// Absence of this parameter means the clearing applies to all charging
	// profiles that match the other criteria in the request." Set it to nil
	// to leave the field absent.
	EvseId *Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 0..1 (section 3.13). Spec:
	// "Optional. Specifies to purpose of the charging profiles that will be
	// cleared, if they meet the other criteria in the request." Set it to
	// nil to leave the field absent.
	ChargingProfilePurpose *ChargingProfilePurposeEnumType
	// StackLevel is stackLevel, integer, 0..1. Spec: "Optional. Specifies
	// the stackLevel for which charging profiles will be cleared, if they
	// meet the other criteria in the request." Set it to nil to leave the
	// field absent.
	StackLevel *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ClearChargingProfileType is the OCPP 2.0.1 class
// ClearChargingProfileType. Section 2.14 describes it as: "A
// ChargingProfile consists of a ChargingSchedule, describing the amount of
// power or current that can be delivered per time interval." It is used by
// ClearChargingProfileRequest to select the charging profiles to clear.
//
// Fields: evseId (integer, 0..1), chargingProfilePurpose
// ([ChargingProfilePurposeEnumType], 0..1), stackLevel (integer, 0..1) and
// customData ([CustomDataType], 0..1).
//
// Not checked, because section 2.14 states no rule for them: the range of
// evseId and of stackLevel. Unlike section 2.9, section 2.14 does not say
// that the lowest stackLevel is 0.
//
// Do not compare two ClearChargingProfileType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.14
// ClearChargingProfileType.
type ClearChargingProfileType struct {
	evseId                 *Integer
	chargingProfilePurpose *ChargingProfilePurposeEnumType
	stackLevel             *Integer
	customData             *CustomDataType
}

// NewClearChargingProfileType creates a new [ClearChargingProfileType] from
// validated fields.
//
// It returns a [*ValidationError] for the field "chargingProfilePurpose"
// if:
//   - ChargingProfilePurpose, when set, is not a
//     [ChargingProfilePurposeEnumType] value (section 3.13). An empty value
//     wraps [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
func NewClearChargingProfileType(
	fields ClearChargingProfileTypeFields,
) (ClearChargingProfileType, error) {
	err := optionalEnum(
		chargingProfilePurposeField,
		chargingProfilePurposeType,
		fields.ChargingProfilePurpose,
		chargingProfilePurposeSection,
	)
	if err != nil {
		return ClearChargingProfileType{}, err
	}

	return ClearChargingProfileType{
		evseId:                 copyPointer(fields.EvseId),
		chargingProfilePurpose: copyPointer(fields.ChargingProfilePurpose),
		stackLevel:             copyPointer(fields.StackLevel),
		customData:             copyPointer(fields.CustomData),
	}, nil
}

// EvseId returns a copy of evseId (section 2.14), or nil if the field is
// absent. An evseId of 0 means the overall Charging Station.
func (c ClearChargingProfileType) EvseId() *Integer {
	return copyPointer(c.evseId)
}

// ChargingProfilePurpose returns a copy of chargingProfilePurpose (section
// 2.14), or nil if the field is absent.
func (c ClearChargingProfileType) ChargingProfilePurpose() *ChargingProfilePurposeEnumType {
	return copyPointer(c.chargingProfilePurpose)
}

// StackLevel returns a copy of stackLevel (section 2.14), or nil if the
// field is absent.
func (c ClearChargingProfileType) StackLevel() *Integer {
	return copyPointer(c.stackLevel)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ClearChargingProfileType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ClearChargingProfileType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	ClearChargingProfileType{evseId: 1, chargingProfilePurpose: TxProfile}
//
// The format may change between releases; do not parse it.
func (c ClearChargingProfileType) String() string {
	text := newClassText("ClearChargingProfileType")
	addOptional(text, "evseId", c.evseId)
	addOptional(text, chargingProfilePurposeField, c.chargingProfilePurpose)
	addOptional(text, stackLevelField, c.stackLevel)
	addOptional(text, "customData", c.customData)

	return text.String()
}
