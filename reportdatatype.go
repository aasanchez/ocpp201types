package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ReportDataType)(nil)

const (
	// reportDataSection is the section of Part 2 that defines
	// ReportDataType.
	reportDataSection = "Datatypes 2.38"
	// variableAttributeType is the spec name of VariableAttributeType.
	variableAttributeType = "VariableAttributeType"
	// variableAttributeRule is the description of variableAttribute in
	// section 2.38, with its cardinality.
	variableAttributeRule = "Required. Attribute data of a variable. " +
		"[cardinality 1..4]"
	// maxVariableAttributes is the most items variableAttribute can hold
	// (cardinality 1..4).
	maxVariableAttributes = 4
	// variableAttributeField is the spec name of the field
	// variableAttribute.
	variableAttributeField = "variableAttribute"
)

// ReportDataTypeFields holds the validated fields of a [ReportDataType]
// (section 2.38). Build each field with its own constructor;
// [NewReportDataType] checks them.
type ReportDataTypeFields struct {
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which a report of Variable is requested."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which report is requested."
	Variable VariableType
	// VariableAttribute is variableAttribute, [VariableAttributeType], 1..4
	// (section 2.50). Spec: "Required. Attribute data of a variable."
	VariableAttribute []VariableAttributeType
	// VariableCharacteristics is variableCharacteristics,
	// [VariableCharacteristicsType], 0..1 (section 2.51). Spec: "Optional.
	// Fixed read-only parameters of a variable." Set it to nil to leave the
	// field absent.
	VariableCharacteristics *VariableCharacteristicsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ReportDataType is the OCPP 2.0.1 class ReportDataType: "Class to report
// components, variables and variable attributes and characteristics."
//
// Fields: component ([ComponentType], 1..1), variable ([VariableType],
// 1..1), variableAttribute ([VariableAttributeType], 1..4),
// variableCharacteristics ([VariableCharacteristicsType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value ReportDataType{} is not valid: it has no
// variableAttribute.
//
// ReportDataType holds a list (variableAttribute), so == does not compile
// for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.38
// ReportDataType.
type ReportDataType struct {
	component               ComponentType
	variable                VariableType
	variableAttribute       []VariableAttributeType
	variableCharacteristics *VariableCharacteristicsType
	customData              *CustomDataType
}

// NewReportDataType creates a new [ReportDataType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - VariableAttribute has 1 to 4 items (section 2.38, cardinality 1..4).
//     An empty list wraps [ErrEmptyValue]; more than 4 items wrap
//     [ErrInvalidValue].
//   - Each item of VariableAttribute meets the rules of
//     [VariableAttributeType]. The zero value VariableAttributeType{} does
//     not. The Field of each error starts with "variableAttribute[i].".
//   - VariableCharacteristics, when set, meets the rules of
//     [VariableCharacteristicsType]. The zero value
//     VariableCharacteristicsType{} does not. The Field of each error
//     starts with "variableCharacteristics.".
func NewReportDataType(fields ReportDataTypeFields) (ReportDataType, error) {
	report := ReportDataType{
		component:               fields.Component,
		variable:                fields.Variable,
		variableAttribute:       cloneList(fields.VariableAttribute),
		variableCharacteristics: copyPointer(fields.VariableCharacteristics),
		customData:              copyPointer(fields.CustomData),
	}

	err := report.validate()
	if err != nil {
		return ReportDataType{}, err
	}

	return report, nil
}

// Component returns component (section 2.38).
func (r ReportDataType) Component() ComponentType {
	return r.component
}

// Variable returns variable (section 2.38).
func (r ReportDataType) Variable() VariableType {
	return r.variable
}

// VariableAttribute returns a copy of variableAttribute (section 2.38). A
// change to the returned slice does not change the [ReportDataType].
func (r ReportDataType) VariableAttribute() []VariableAttributeType {
	return slices.Clone(r.variableAttribute)
}

// VariableCharacteristics returns a copy of variableCharacteristics
// (section 2.38), or nil if the field is absent.
func (r ReportDataType) VariableCharacteristics() *VariableCharacteristicsType {
	return copyPointer(r.variableCharacteristics)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (r ReportDataType) CustomData() *CustomDataType {
	return copyPointer(r.customData)
}

// String returns a text form of the [ReportDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	ReportDataType{component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}, variableAttribute: [1 item]}
//
// The format may change between releases; do not parse it.
func (r ReportDataType) String() string {
	text := newClassText("ReportDataType")
	text.add("component", r.component.String())
	text.add("variable", r.variable.String())
	text.list(variableAttributeField, len(r.variableAttribute))
	addOptional(text, "variableCharacteristics", r.variableCharacteristics)
	addOptional(text, "customData", r.customData)

	return text.String()
}

// validate reports whether the [ReportDataType] meets the rules of section
// 2.38 and of the sections of its fields. It returns nil for every value
// from [NewReportDataType]. For the zero value ReportDataType{}, it
// returns the *ValidationError of variableAttribute, which wraps
// [ErrEmptyValue]. validate never panics.
func (r ReportDataType) validate() error {
	const countAndCharacteristics = 2

	errs := make(
		[]error,
		noLength,
		len(r.variableAttribute)+countAndCharacteristics,
	)
	errs = append(errs, r.checkVariableAttributeCount())

	for index, attribute := range r.variableAttribute {
		field := variableAttributeField + "[" + strconv.Itoa(index) + "]"
		errs = append(errs, optionalClass(field, &attribute))
	}

	errs = append(errs, optionalClass(
		"variableCharacteristics", r.variableCharacteristics,
	))

	return errors.Join(errs...)
}

// checkVariableAttributeCount reports whether variableAttribute has 1 to 4
// items (cardinality 1..4).
func (r ReportDataType) checkVariableAttributeCount() error {
	count := len(r.variableAttribute)

	switch {
	case count == noLength:
		return emptyValue(
			variableAttributeField,
			variableAttributeType,
			variableAttributeRule,
			reportDataSection,
		)
	case count > maxVariableAttributes:
		return invalidValue(
			variableAttributeField,
			variableAttributeType,
			itemCount(count),
			variableAttributeRule,
			reportDataSection,
		)
	default:
		return nil
	}
}
