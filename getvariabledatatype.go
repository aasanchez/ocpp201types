package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*GetVariableDataType)(nil)

// GetVariableDataTypeFields holds the validated fields of a
// [GetVariableDataType] (section 2.25). Build each field with its own
// constructor; [NewGetVariableDataType] checks them.
type GetVariableDataTypeFields struct {
	// AttributeType is attributeType, [AttributeEnumType], 0..1 (section
	// 3.2). Spec: "Optional. Attribute type for which value is requested.
	// When absent, default Actual is assumed." Set it to nil to leave the
	// field absent.
	AttributeType *AttributeEnumType
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which the Variable is requested."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which the attribute value is requested."
	Variable VariableType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// GetVariableDataType is the OCPP 2.0.1 class GetVariableDataType: "Class
// to hold parameters for GetVariables request."
//
// Fields: attributeType ([AttributeEnumType], 0..1), component
// ([ComponentType], 1..1), variable ([VariableType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// Do not compare two GetVariableDataType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.25
// GetVariableDataType.
type GetVariableDataType struct {
	attributeType *AttributeEnumType
	component     ComponentType
	variable      VariableType
	customData    *CustomDataType
}

// NewGetVariableDataType creates a new [GetVariableDataType] from validated
// fields.
//
// It returns a [*ValidationError] for the field "attributeType" if:
//   - AttributeType is set and is not an [AttributeEnumType] value (section
//     3.2). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
func NewGetVariableDataType(
	fields GetVariableDataTypeFields,
) (GetVariableDataType, error) {
	err := optionalEnum(
		"attributeType",
		attributeEnumType,
		fields.AttributeType,
		attributeEnumSection,
	)
	if err != nil {
		return GetVariableDataType{}, err
	}

	return GetVariableDataType{
		attributeType: copyPointer(fields.AttributeType),
		component:     fields.Component,
		variable:      fields.Variable,
		customData:    copyPointer(fields.CustomData),
	}, nil
}

// AttributeType returns a copy of attributeType (section 2.25), or nil if
// the field is absent. The spec default is Actual.
func (g GetVariableDataType) AttributeType() *AttributeEnumType {
	return copyPointer(g.attributeType)
}

// Component returns component (section 2.25).
func (g GetVariableDataType) Component() ComponentType {
	return g.component
}

// Variable returns variable (section 2.25).
func (g GetVariableDataType) Variable() VariableType {
	return g.variable
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (g GetVariableDataType) CustomData() *CustomDataType {
	return copyPointer(g.customData)
}

// String returns a text form of the [GetVariableDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	GetVariableDataType{attributeType: Target,
//		component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (g GetVariableDataType) String() string {
	text := newClassText("GetVariableDataType")
	addOptional(text, "attributeType", g.attributeType)
	text.add("component", g.component.String())
	text.add("variable", g.variable.String())
	addOptional(text, "customData", g.customData)

	return text.String()
}
