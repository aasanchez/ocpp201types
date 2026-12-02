package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingLimitType)(nil)

const (
	// chargingLimitSourceField is the spec name of the field
	// chargingLimitSource.
	chargingLimitSourceField = "chargingLimitSource"
	// chargingLimitSourceType is the spec name of
	// ChargingLimitSourceEnumType.
	chargingLimitSourceType = "ChargingLimitSourceEnumType"
	// chargingLimitSourceSection is the section of
	// ChargingLimitSourceEnumType.
	chargingLimitSourceSection = "Enumerations 3.11"
)

// ChargingLimitTypeFields holds the validated fields of a
// [ChargingLimitType] (section 2.7). Build each field with its own
// constructor; [NewChargingLimitType] checks them.
type ChargingLimitTypeFields struct {
	// ChargingLimitSource is chargingLimitSource,
	// [ChargingLimitSourceEnumType], 1..1 (section 3.11). Spec: "Required.
	// Represents the source of the charging limit."
	ChargingLimitSource ChargingLimitSourceEnumType
	// IsGridCritical is isGridCritical, boolean, 0..1. Spec: "Optional.
	// Indicates whether the charging limit is critical for the grid." Set
	// it to nil to leave the field absent.
	IsGridCritical *bool
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingLimitType is the OCPP 2.0.1 class ChargingLimitType. Section 2.7
// gives it no description; it is used by NotifyChargingLimitRequest.
//
// Fields: chargingLimitSource ([ChargingLimitSourceEnumType], 1..1),
// isGridCritical (boolean, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingLimitType{} is not valid: it has no
// chargingLimitSource.
//
// Do not compare two ChargingLimitType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.7
// ChargingLimitType.
type ChargingLimitType struct {
	chargingLimitSource ChargingLimitSourceEnumType
	isGridCritical      *bool
	customData          *CustomDataType
}

// NewChargingLimitType creates a new [ChargingLimitType] from validated
// fields.
//
// It returns a [*ValidationError] for the field "chargingLimitSource" if:
//   - ChargingLimitSource is not a [ChargingLimitSourceEnumType] value
//     (sections 2.7 and 3.11): "Required". An empty value wraps
//     [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
func NewChargingLimitType(
	fields ChargingLimitTypeFields,
) (ChargingLimitType, error) {
	err := requiredEnum(
		chargingLimitSourceField,
		chargingLimitSourceType,
		fields.ChargingLimitSource,
		"Required. Represents the source of the charging limit.",
		"Datatypes 2.7",
		chargingLimitSourceSection,
	)
	if err != nil {
		return ChargingLimitType{}, err
	}

	return ChargingLimitType{
		chargingLimitSource: fields.ChargingLimitSource,
		isGridCritical:      copyPointer(fields.IsGridCritical),
		customData:          copyPointer(fields.CustomData),
	}, nil
}

// ChargingLimitSource returns chargingLimitSource (section 2.7).
func (c ChargingLimitType) ChargingLimitSource() ChargingLimitSourceEnumType {
	return c.chargingLimitSource
}

// IsGridCritical returns a copy of isGridCritical (section 2.7), or nil if
// the field is absent.
func (c ChargingLimitType) IsGridCritical() *bool {
	return copyPointer(c.isGridCritical)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingLimitType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingLimitType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ChargingLimitType{chargingLimitSource: EMS, isGridCritical: true}
//
// The format may change between releases; do not parse it.
func (c ChargingLimitType) String() string {
	text := newClassText("ChargingLimitType")
	text.add(chargingLimitSourceField, c.chargingLimitSource.String())
	addOptionalBool(text, "isGridCritical", c.isGridCritical)
	addOptional(text, "customData", c.customData)

	return text.String()
}
