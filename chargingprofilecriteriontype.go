package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileCriterionType)(nil)

const (
	// chargingProfileCriterionSection is the section of Part 2 that defines
	// ChargingProfileCriterionType.
	chargingProfileCriterionSection = "Datatypes 2.9"
	// chargingProfilePurposeField is the spec name of the field
	// chargingProfilePurpose.
	chargingProfilePurposeField = "chargingProfilePurpose"
	// chargingProfilePurposeType is the spec name of
	// ChargingProfilePurposeEnumType.
	chargingProfilePurposeType = "ChargingProfilePurposeEnumType"
	// chargingProfilePurposeSection is the section of
	// ChargingProfilePurposeEnumType.
	chargingProfilePurposeSection = "Enumerations 3.13"
	// stackLevelField is the spec name of the field stackLevel.
	stackLevelField = "stackLevel"
	// stackLevelRule is the description of stackLevel in section 2.9. It
	// states the rule that the lowest level is 0.
	stackLevelRule = "Optional. Value determining level in hierarchy stack " +
		"of profiles. Higher values have precedence over lower values. " +
		"Lowest level is 0."
	// minStackLevel is the lowest stackLevel that stackLevelRule allows.
	minStackLevel = 0
	// criterionLimitSourceRule is the description of chargingLimitSource in
	// section 2.9, with its cardinality.
	criterionLimitSourceRule = "Optional. For which charging limit sources, " +
		"charging profiles SHALL be reported. If omitted, the Charging " +
		"Station SHALL not filter on chargingLimitSource. [cardinality 0..4]"
	// maxCriterionLimitSources is the most items chargingLimitSource can
	// hold (cardinality 0..4).
	maxCriterionLimitSources = 4
)

// ChargingProfileCriterionTypeFields holds the validated fields of a
// [ChargingProfileCriterionType] (section 2.9). Build each field with its
// own constructor; [NewChargingProfileCriterionType] checks them.
type ChargingProfileCriterionTypeFields struct {
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 0..1 (section 3.13). Spec:
	// "Optional. Defines the purpose of the schedule transferred by this
	// profile" Set it to nil to leave the field absent.
	ChargingProfilePurpose *ChargingProfilePurposeEnumType
	// StackLevel is stackLevel, integer, 0..1. Spec: "Optional. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0." Set it to nil to
	// leave the field absent.
	StackLevel *Integer
	// ChargingProfileId is chargingProfileId, integer, 0..*. Spec:
	// "Optional. List of all the chargingProfileIds requested. Any
	// ChargingProfile that matches one of these profiles will be reported.
	// If omitted, the Charging Station SHALL not filter on
	// chargingProfileId. This field SHALL NOT contain more ids than set in
	// ChargingProfileEntries.maxLimit" Leave it empty to leave the field
	// absent.
	ChargingProfileId []Integer
	// ChargingLimitSource is chargingLimitSource,
	// [ChargingLimitSourceEnumType], 0..4 (section 3.11). Spec: "Optional.
	// For which charging limit sources, charging profiles SHALL be
	// reported. If omitted, the Charging Station SHALL not filter on
	// chargingLimitSource." Leave it empty to leave the field absent.
	ChargingLimitSource []ChargingLimitSourceEnumType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingProfileCriterionType is the OCPP 2.0.1 class
// ChargingProfileCriterionType. Section 2.9 describes it as: "A
// ChargingProfile consists of ChargingSchedule, describing the amount of
// power or current that can be delivered per time interval." It is used by
// GetChargingProfilesRequest to select the charging profiles to report.
//
// Fields: chargingProfilePurpose ([ChargingProfilePurposeEnumType], 0..1),
// stackLevel (integer, 0..1), chargingProfileId (integer, 0..*),
// chargingLimitSource ([ChargingLimitSourceEnumType], 0..4) and customData
// ([CustomDataType], 0..1).
//
// Not checked, because a type cannot know it: the configuration variable
// ChargingProfileEntries.maxLimit, which limits the number of
// chargingProfileId items. The JSON schema gives chargingProfileId and
// chargingLimitSource at least one item (minItems 1); an empty list means
// the field is absent.
//
// ChargingProfileCriterionType holds lists (chargingProfileId and
// chargingLimitSource), so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.9
// ChargingProfileCriterionType.
type ChargingProfileCriterionType struct {
	chargingProfilePurpose *ChargingProfilePurposeEnumType
	stackLevel             *Integer
	chargingProfileId      []Integer
	chargingLimitSource    []ChargingLimitSourceEnumType
	customData             *CustomDataType
}

// NewChargingProfileCriterionType creates a new
// [ChargingProfileCriterionType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingProfilePurpose, when set, is a
//     [ChargingProfilePurposeEnumType] value (section 3.13).
//   - StackLevel, when set, is 0 or more. Section 2.9: "Lowest level is
//     0." A negative value wraps [ErrInvalidValue].
//   - ChargingLimitSource has at most 4 items (section 2.9, cardinality
//     0..4). More items wrap [ErrInvalidValue].
//   - Each item of ChargingLimitSource is a [ChargingLimitSourceEnumType]
//     value (section 3.11). The Field of each error is
//     "chargingLimitSource[i]".
//
// An empty enumeration value wraps [ErrEmptyValue]; any other value that is
// not in the enumeration wraps [ErrInvalidValue].
func NewChargingProfileCriterionType(
	fields ChargingProfileCriterionTypeFields,
) (ChargingProfileCriterionType, error) {
	err := errors.Join(
		optionalEnum(
			chargingProfilePurposeField,
			chargingProfilePurposeType,
			fields.ChargingProfilePurpose,
			chargingProfilePurposeSection,
		),
		criterionStackLevel(fields.StackLevel),
		maxItems(
			chargingLimitSourceField,
			chargingLimitSourceType,
			criterionLimitSourceRule,
			chargingProfileCriterionSection,
			len(fields.ChargingLimitSource),
			maxCriterionLimitSources,
		),
		enumItems(
			chargingLimitSourceField,
			chargingLimitSourceType,
			fields.ChargingLimitSource,
			chargingLimitSourceSection,
		),
	)
	if err != nil {
		return ChargingProfileCriterionType{}, err
	}

	return ChargingProfileCriterionType{
		chargingProfilePurpose: copyPointer(fields.ChargingProfilePurpose),
		stackLevel:             copyPointer(fields.StackLevel),
		chargingProfileId:      cloneList(fields.ChargingProfileId),
		chargingLimitSource:    cloneList(fields.ChargingLimitSource),
		customData:             copyPointer(fields.CustomData),
	}, nil
}

// ChargingProfilePurpose returns a copy of chargingProfilePurpose (section
// 2.9), or nil if the field is absent.
func (c ChargingProfileCriterionType) ChargingProfilePurpose() *ChargingProfilePurposeEnumType {
	return copyPointer(c.chargingProfilePurpose)
}

// StackLevel returns a copy of stackLevel (section 2.9), 0 or more, or nil
// if the field is absent.
func (c ChargingProfileCriterionType) StackLevel() *Integer {
	return copyPointer(c.stackLevel)
}

// ChargingProfileId returns a copy of chargingProfileId (section 2.9), or
// nil if the field is absent. A change to the returned slice does not
// change the [ChargingProfileCriterionType].
func (c ChargingProfileCriterionType) ChargingProfileId() []Integer {
	return slices.Clone(c.chargingProfileId)
}

// ChargingLimitSource returns a copy of chargingLimitSource (section 2.9),
// or nil if the field is absent. A change to the returned slice does not
// change the [ChargingProfileCriterionType].
func (c ChargingProfileCriterionType) ChargingLimitSource() []ChargingLimitSourceEnumType {
	return slices.Clone(c.chargingLimitSource)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingProfileCriterionType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingProfileCriterionType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name, and a list only by its length. For example:
//
//	ChargingProfileCriterionType{chargingProfilePurpose: TxProfile,
//	stackLevel: 0, chargingLimitSource: [2 items]}
//
// The format may change between releases; do not parse it.
func (c ChargingProfileCriterionType) String() string {
	text := newClassText("ChargingProfileCriterionType")
	addOptional(text, chargingProfilePurposeField, c.chargingProfilePurpose)
	addOptional(text, stackLevelField, c.stackLevel)
	text.list("chargingProfileId", len(c.chargingProfileId))
	text.list(chargingLimitSourceField, len(c.chargingLimitSource))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// criterionStackLevel checks stackLevel of section 2.9. It returns nil when
// the field is absent (value is nil) or holds 0 or more. Otherwise it
// returns a [*ValidationError] that wraps [ErrInvalidValue].
func criterionStackLevel(value *Integer) error {
	if value == nil || value.Value() >= minStackLevel {
		return nil
	}

	return invalidValue(
		stackLevelField,
		integerType,
		value.String(),
		stackLevelRule,
		chargingProfileCriterionSection,
	)
}
