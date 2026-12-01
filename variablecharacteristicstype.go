package ocpp201types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*VariableCharacteristicsType)(nil)

const (
	// variableCharacteristicsSection is the section of Part 2 that defines
	// VariableCharacteristicsType.
	variableCharacteristicsSection = "Datatypes 2.51"
	// dataEnumSection is the section of DataEnumType.
	dataEnumSection = "Enumerations 3.26"
	// dataEnumType is the spec name of DataEnumType.
	dataEnumType = "DataEnumType"
	// dataTypeRule is the description of dataType in section 2.51.
	dataTypeRule = "Required. Data type of this variable."
	// valuesListRule is the rule on valuesList in section 2.51.
	valuesListRule = "Optional. Mandatory when dataType = OptionList, " +
		"MemberList or SequenceList."
)

// VariableCharacteristicsTypeFields holds the validated fields of a
// [VariableCharacteristicsType] (section 2.51). Build each field with its
// own constructor; [NewVariableCharacteristicsType] checks them.
type VariableCharacteristicsTypeFields struct {
	// Unit is unit, string[0..16], 0..1. Spec: "Optional. Unit of the
	// variable. When the transmitted value has a unit, this field SHALL be
	// included." Set it to nil to leave the field absent.
	Unit *String16
	// DataType is dataType, [DataEnumType], 1..1 (section 3.26). Spec:
	// "Required. Data type of this variable."
	DataType DataEnumType
	// MinLimit is minLimit, decimal, 0..1. Spec: "Optional. Minimum possible
	// value of this variable." Set it to nil to leave the field absent.
	MinLimit *Decimal
	// MaxLimit is maxLimit, decimal, 0..1. Spec: "Optional. Maximum possible
	// value of this variable. When the datatype of this Variable is String,
	// OptionList, SequenceList or MemberList, this field defines the maximum
	// length of the (CSV) string." Set it to nil to leave the field absent.
	MaxLimit *Decimal
	// ValuesList is valuesList, string[0..1000], 0..1. Spec: "Optional.
	// Mandatory when dataType = OptionList, MemberList or SequenceList.
	// valuesList specifies the allowed values for the type." It is a comma
	// separated list. Set it to nil to leave the field absent.
	ValuesList *String1000
	// SupportsMonitoring is supportsMonitoring, boolean, 1..1. Spec:
	// "Required. Flag indicating if this variable supports monitoring."
	SupportsMonitoring bool
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VariableCharacteristicsType is the OCPP 2.0.1 class
// VariableCharacteristicsType: "Fixed read-only parameters of a variable."
//
// Fields: unit (string[0..16], 0..1), dataType ([DataEnumType], 1..1),
// minLimit (decimal, 0..1), maxLimit (decimal, 0..1), valuesList
// (string[0..1000], 0..1), supportsMonitoring (boolean, 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value VariableCharacteristicsType{} is not valid: it has no
// dataType.
//
// Not checked, because a type library cannot know it: whether the value
// has a unit ("When the transmitted value has a unit, this field SHALL be
// included"). The spec states no order of minLimit and maxLimit.
//
// Do not compare two VariableCharacteristicsType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.51
// VariableCharacteristicsType.
type VariableCharacteristicsType struct {
	unit               *String16
	dataType           DataEnumType
	minLimit           *Decimal
	maxLimit           *Decimal
	valuesList         *String1000
	supportsMonitoring bool
	customData         *CustomDataType
}

// NewVariableCharacteristicsType creates a new
// [VariableCharacteristicsType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - DataType is "Required" and is a [DataEnumType] value (sections 2.51
//     and 3.26). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - ValuesList is set when DataType is OptionList, MemberList or
//     SequenceList. Section 2.51: "Mandatory when dataType = OptionList,
//     MemberList or SequenceList." The error wraps ErrEmptyValue.
func NewVariableCharacteristicsType(
	fields VariableCharacteristicsTypeFields,
) (VariableCharacteristicsType, error) {
	characteristics := VariableCharacteristicsType{
		unit:               copyPointer(fields.Unit),
		dataType:           fields.DataType,
		minLimit:           copyPointer(fields.MinLimit),
		maxLimit:           copyPointer(fields.MaxLimit),
		valuesList:         copyPointer(fields.ValuesList),
		supportsMonitoring: fields.SupportsMonitoring,
		customData:         copyPointer(fields.CustomData),
	}

	err := characteristics.validate()
	if err != nil {
		return VariableCharacteristicsType{}, err
	}

	return characteristics, nil
}

// Unit returns a copy of unit (section 2.51), or nil if the field is
// absent.
func (v VariableCharacteristicsType) Unit() *String16 {
	return copyPointer(v.unit)
}

// DataType returns dataType (section 2.51).
func (v VariableCharacteristicsType) DataType() DataEnumType {
	return v.dataType
}

// MinLimit returns a copy of minLimit (section 2.51), or nil if the field
// is absent.
func (v VariableCharacteristicsType) MinLimit() *Decimal {
	return copyPointer(v.minLimit)
}

// MaxLimit returns a copy of maxLimit (section 2.51), or nil if the field
// is absent.
func (v VariableCharacteristicsType) MaxLimit() *Decimal {
	return copyPointer(v.maxLimit)
}

// ValuesList returns a copy of valuesList (section 2.51), or nil if the
// field is absent.
func (v VariableCharacteristicsType) ValuesList() *String1000 {
	return copyPointer(v.valuesList)
}

// SupportsMonitoring returns supportsMonitoring (section 2.51).
func (v VariableCharacteristicsType) SupportsMonitoring() bool {
	return v.supportsMonitoring
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VariableCharacteristicsType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VariableCharacteristicsType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. For example:
//
//	VariableCharacteristicsType{unit: A, dataType: decimal, maxLimit: 32,
//		supportsMonitoring: true}
//
// The format may change between releases; do not parse it.
func (v VariableCharacteristicsType) String() string {
	text := newClassText("VariableCharacteristicsType")
	addOptional(text, "unit", v.unit)
	text.add("dataType", v.dataType.String())
	addOptional(text, "minLimit", v.minLimit)
	addOptional(text, "maxLimit", v.maxLimit)
	addOptional(text, "valuesList", v.valuesList)
	text.add("supportsMonitoring", strconv.FormatBool(v.supportsMonitoring))
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VariableCharacteristicsType] meets the
// rules of sections 2.51 and 3.26. It returns nil for every value from
// [NewVariableCharacteristicsType]. For the zero value
// VariableCharacteristicsType{}, it returns the *ValidationError of
// dataType, which wraps [ErrEmptyValue]. validate never panics.
func (v VariableCharacteristicsType) validate() error {
	errs := []error{requiredEnum(
		"dataType",
		dataEnumType,
		v.dataType,
		dataTypeRule,
		variableCharacteristicsSection,
		dataEnumSection,
	)}

	if v.needsValuesList() && v.valuesList == nil {
		errs = append(errs, emptyValue(
			"valuesList",
			"string[0..1000]",
			valuesListRule,
			variableCharacteristicsSection,
		))
	}

	return errors.Join(errs...)
}

// needsValuesList reports whether dataType is OptionList, MemberList or
// SequenceList, the data types that need a valuesList (section 2.51).
func (v VariableCharacteristicsType) needsValuesList() bool {
	return v.dataType == DataEnumTypeOptionList ||
		v.dataType == DataEnumTypeMemberList ||
		v.dataType == DataEnumTypeSequenceList
}
