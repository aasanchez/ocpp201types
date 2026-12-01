//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ComponentVariableType)(nil)

// ComponentVariableTypeFields holds the validated fields of a
// [ComponentVariableType] (section 2.17). Build each field with its own
// constructor; [NewComponentVariableType] checks them.
type ComponentVariableTypeFields struct {
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which a report of Variable is requested."
	Component ComponentType
	// Variable is variable, [VariableType], 0..1 (section 2.53). Spec:
	// "Optional. Variable(s) for which the report is requested." Set it to
	// nil to leave the field absent.
	Variable *VariableType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ComponentVariableType is the OCPP 2.0.1 class ComponentVariableType:
// "Class to report components, variables and variable attributes and
// characteristics."
//
// Fields: component ([ComponentType], 1..1), variable ([VariableType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// Do not compare two ComponentVariableType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.17
// ComponentVariableType.
type ComponentVariableType struct {
	component  ComponentType
	variable   *VariableType
	customData *CustomDataType
}

// NewComponentVariableType creates a new [ComponentVariableType] from
// validated fields (section 2.17). It cannot fail: section 2.17 states no
// rule beyond the field types, and every [ComponentType] and [VariableType]
// value, including the zero values, is valid.
func NewComponentVariableType(
	fields ComponentVariableTypeFields,
) ComponentVariableType {
	return ComponentVariableType{
		component:  fields.Component,
		variable:   copyPointer(fields.Variable),
		customData: copyPointer(fields.CustomData),
	}
}

// Component returns component (section 2.17).
func (c ComponentVariableType) Component() ComponentType {
	return c.component
}

// Variable returns a copy of variable (section 2.17), or nil if the field
// is absent.
func (c ComponentVariableType) Variable() *VariableType {
	return copyPointer(c.variable)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ComponentVariableType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ComponentVariableType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	ComponentVariableType{component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (c ComponentVariableType) String() string {
	text := newClassText("ComponentVariableType")
	text.add("component", c.component.String())
	addOptional(text, "variable", c.variable)
	addOptional(text, "customData", c.customData)

	return text.String()
}
