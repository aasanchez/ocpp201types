package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SetVariableDataType)(nil)

// SetVariableDataTypeFields holds the validated fields of a
// [SetVariableDataType] (section 2.44). Build each field with its own
// constructor; [NewSetVariableDataType] checks them.
type SetVariableDataTypeFields struct {
	// AttributeType is attributeType, [AttributeEnumType], 0..1 (section
	// 3.2). Spec: "Optional. Type of attribute: Actual, Target, MinSet,
	// MaxSet. Default is Actual when omitted." Set it to nil to leave the
	// field absent.
	AttributeType *AttributeEnumType
	// AttributeValue is attributeValue, string[0..1000], 1..1. Spec:
	// "Required. Value to be assigned to attribute of variable. The value
	// is allowed to be an empty string (""). The Configuration Variable
	// ConfigurationValueSize can be used to limit
	// SetVariableData.attributeValue and VariableCharacteristics.valueList.
	// The max size of these values will always remain equal."
	AttributeValue String1000
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. The component for which the variable data is set."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Specifies the that needs to be set."
	Variable VariableType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetVariableDataType is the OCPP 2.0.1 class SetVariableDataType. Section
// 2.44 gives it no description; it is used by SetVariablesRequest.
//
// Fields: attributeType ([AttributeEnumType], 0..1), attributeValue
// (string[0..1000], 1..1), component
// ([ComponentType], 1..1), variable ([VariableType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// Do not compare two SetVariableDataType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.44
// SetVariableDataType.
type SetVariableDataType struct {
	attributeType  *AttributeEnumType
	attributeValue String1000
	component      ComponentType
	variable       VariableType
	customData     *CustomDataType
}

// NewSetVariableDataType creates a new [SetVariableDataType] from validated
// fields.
//
// It returns a [*ValidationError] for the field "attributeType" if:
//   - AttributeType is set and is not an [AttributeEnumType] value (section
//     3.2). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
func NewSetVariableDataType(
	fields SetVariableDataTypeFields,
) (SetVariableDataType, error) {
	err := optionalEnum(
		"attributeType",
		attributeEnumType,
		fields.AttributeType,
		attributeEnumSection,
	)
	if err != nil {
		return SetVariableDataType{}, err
	}

	return SetVariableDataType{
		attributeType:  copyPointer(fields.AttributeType),
		attributeValue: fields.AttributeValue,
		component:      fields.Component,
		variable:       fields.Variable,
		customData:     copyPointer(fields.CustomData),
	}, nil
}

// AttributeType returns a copy of attributeType (section 2.44), or nil if
// the field is absent. The spec default is Actual.
func (s SetVariableDataType) AttributeType() *AttributeEnumType {
	return copyPointer(s.attributeType)
}

// AttributeValue returns attributeValue (section 2.44).
func (s SetVariableDataType) AttributeValue() String1000 {
	return s.attributeValue
}

// Component returns component (section 2.44).
func (s SetVariableDataType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.44).
func (s SetVariableDataType) Variable() VariableType {
	return s.variable
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetVariableDataType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetVariableDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	SetVariableDataType{attributeType: Target, attributeValue: 16,
//		component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (s SetVariableDataType) String() string {
	text := newClassText("SetVariableDataType")
	addOptional(text, "attributeType", s.attributeType)
	text.add("attributeValue", s.attributeValue.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "customData", s.customData)

	return text.String()
}
