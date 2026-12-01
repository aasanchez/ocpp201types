package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*GetVariableResultType)(nil)

const (
	// getVariableResultSection is the section of Part 2 that defines
	// GetVariableResultType.
	getVariableResultSection = "Datatypes 2.26"
	// getVariableStatusSection is the section of GetVariableStatusEnumType.
	getVariableStatusSection = "Enumerations 3.41"
	// getVariableStatusType is the spec name of GetVariableStatusEnumType.
	getVariableStatusType = "GetVariableStatusEnumType"
	// getVariableStatusRule is the description of attributeStatus in
	// section 2.26.
	getVariableStatusRule = "Required. Result status of getting the " +
		"variable."
	// attributeValueAcceptedRule is the rule on attributeValue in section
	// 2.26.
	attributeValueAcceptedRule = "This field can only be empty when the " +
		"given status is NOT accepted."
)

// GetVariableResultTypeFields holds the validated fields of a
// [GetVariableResultType] (section 2.26). Build each field with its own
// constructor; [NewGetVariableResultType] checks them.
type GetVariableResultTypeFields struct {
	// AttributeStatus is attributeStatus, [GetVariableStatusEnumType], 1..1
	// (section 3.41). Spec: "Required. Result status of getting the
	// variable."
	AttributeStatus GetVariableStatusEnumType
	// AttributeType is attributeType, [AttributeEnumType], 0..1 (section
	// 3.2). Spec: "Optional. Attribute type for which value is requested.
	// When absent, default Actual is assumed." Set it to nil to leave the
	// field absent.
	AttributeType *AttributeEnumType
	// AttributeValue is attributeValue, string[0..2500], 0..1. Spec:
	// "Optional. Value of requested attribute type of component- variable.
	// This field can only be empty when the given status is NOT accepted.
	// The Configuration Variable ReportingValueSize can be used to limit
	// GetVariableResult.attributeValue, VariableAttribute.value and
	// EventData.actualValue. The max size of these values will always
	// remain equal." Set it to nil to leave the field absent.
	AttributeValue *String2500
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which the Variable is requested."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which the attribute value is requested."
	Variable VariableType
	// AttributeStatusInfo is attributeStatusInfo, [StatusInfoType], 0..1
	// (section 2.47). Spec: "Optional. Detailed attribute status
	// information." Set it to nil to leave the field absent.
	AttributeStatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// GetVariableResultType is the OCPP 2.0.1 class GetVariableResultType:
// "Class to hold results of GetVariables request."
//
// Fields: attributeStatus ([GetVariableStatusEnumType], 1..1),
// attributeType ([AttributeEnumType], 0..1), attributeValue
// (string[0..2500], 0..1), component ([ComponentType], 1..1), variable
// ([VariableType], 1..1), attributeStatusInfo ([StatusInfoType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value GetVariableResultType{} is not valid: it has no
// attributeStatus.
//
// Do not compare two GetVariableResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.26
// GetVariableResultType.
type GetVariableResultType struct {
	attributeStatus     GetVariableStatusEnumType
	attributeType       *AttributeEnumType
	attributeValue      *String2500
	component           ComponentType
	variable            VariableType
	attributeStatusInfo *StatusInfoType
	customData          *CustomDataType
}

// NewGetVariableResultType creates a new [GetVariableResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - AttributeStatus is "Required" and is a [GetVariableStatusEnumType]
//     value (sections 2.26 and 3.41).
//   - AttributeType, when set, is an [AttributeEnumType] value (section
//     3.2).
//   - AttributeValue is set when AttributeStatus is Accepted. Section 2.26:
//     "This field can only be empty when the given status is NOT
//     accepted." The error wraps [ErrEmptyValue]. An attributeValue that
//     is set to the empty string ("") is present, so it meets the rule:
//     the value of a variable can be the empty string.
//
// For an enumeration, an empty value wraps ErrEmptyValue; any other value
// that is not in the enumeration wraps [ErrInvalidValue].
func NewGetVariableResultType(
	fields GetVariableResultTypeFields,
) (GetVariableResultType, error) {
	result := GetVariableResultType{
		attributeStatus:     fields.AttributeStatus,
		attributeType:       copyPointer(fields.AttributeType),
		attributeValue:      copyPointer(fields.AttributeValue),
		component:           fields.Component,
		variable:            fields.Variable,
		attributeStatusInfo: copyPointer(fields.AttributeStatusInfo),
		customData:          copyPointer(fields.CustomData),
	}

	err := result.validate()
	if err != nil {
		return GetVariableResultType{}, err
	}

	return result, nil
}

// AttributeStatus returns attributeStatus (section 2.26).
func (g GetVariableResultType) AttributeStatus() GetVariableStatusEnumType {
	return g.attributeStatus
}

// AttributeType returns a copy of attributeType (section 2.26), or nil if
// the field is absent. The spec default is Actual.
func (g GetVariableResultType) AttributeType() *AttributeEnumType {
	return copyPointer(g.attributeType)
}

// AttributeValue returns a copy of attributeValue (section 2.26), or nil if
// the field is absent.
func (g GetVariableResultType) AttributeValue() *String2500 {
	return copyPointer(g.attributeValue)
}

// Component returns component (section 2.26).
func (g GetVariableResultType) Component() ComponentType {
	return g.component
}

// Variable returns variable (section 2.26).
func (g GetVariableResultType) Variable() VariableType {
	return g.variable
}

// AttributeStatusInfo returns a copy of attributeStatusInfo (section 2.26),
// or nil if the field is absent.
func (g GetVariableResultType) AttributeStatusInfo() *StatusInfoType {
	return copyPointer(g.attributeStatusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (g GetVariableResultType) CustomData() *CustomDataType {
	return copyPointer(g.customData)
}

// String returns a text form of the [GetVariableResultType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	GetVariableResultType{attributeStatus: Accepted, attributeValue: 32,
//		component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (g GetVariableResultType) String() string {
	text := newClassText("GetVariableResultType")
	text.add("attributeStatus", g.attributeStatus.String())
	addOptional(text, "attributeType", g.attributeType)
	addOptional(text, "attributeValue", g.attributeValue)
	text.add("component", g.component.String())
	text.add("variable", g.variable.String())
	addOptional(text, "attributeStatusInfo", g.attributeStatusInfo)
	addOptional(text, "customData", g.customData)

	return text.String()
}

// validate reports whether the [GetVariableResultType] meets the rules of
// sections 2.26, 3.2 and 3.41. It returns nil for every value from
// [NewGetVariableResultType]. validate never panics.
func (g GetVariableResultType) validate() error {
	errs := []error{
		requiredEnum(
			"attributeStatus",
			getVariableStatusType,
			g.attributeStatus,
			getVariableStatusRule,
			getVariableResultSection,
			getVariableStatusSection,
		),
		optionalEnum(
			"attributeType",
			attributeEnumType,
			g.attributeType,
			attributeEnumSection,
		),
	}

	if g.attributeStatus == GetVariableStatusEnumTypeAccepted &&
		g.attributeValue == nil {
		errs = append(errs, emptyValue(
			"attributeValue",
			attributeValueType,
			attributeValueAcceptedRule,
			getVariableResultSection,
		))
	}

	return errors.Join(errs...)
}
