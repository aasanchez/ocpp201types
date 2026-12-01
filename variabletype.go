//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*VariableType)(nil)

// VariableTypeFields holds the validated fields of a [VariableType]
// (section 2.53). Build each field with its own constructor;
// [NewVariableType] copies them.
type VariableTypeFields struct {
	// Name is name, identifierString[0..50], 1..1. Spec: "Required. Name of
	// the variable. Name should be taken from the list of standardized
	// variable names whenever possible. Case Insensitive. strongly advised
	// to use Camel Case."
	Name IdentifierString50
	// Instance is instance, identifierString[0..50], 0..1. Spec: "Optional.
	// Name of instance in case the variable exists as multiple instances.
	// Case Insensitive. strongly advised to use Camel Case." Set it to nil
	// to leave the field absent.
	Instance *IdentifierString50
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VariableType is the OCPP 2.0.1 class VariableType: "Reference key to a
// component-variable."
//
// Fields: name (identifierString[0..50], 1..1), instance
// (identifierString[0..50], 0..1) and customData ([CustomDataType], 0..1).
//
// The spec advises standardized names and Camel Case ("should", "strongly
// advised"); those are advice, not rules, so they are not checked.
//
// Do not compare two VariableType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one, with Equal
// for name and instance, which are case-insensitive.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.53 VariableType.
type VariableType struct {
	name       IdentifierString50
	instance   *IdentifierString50
	customData *CustomDataType
}

// NewVariableType creates a new [VariableType] from validated fields. It
// cannot fail: section 2.53 states no rule beyond the types of the fields,
// which their constructors check.
func NewVariableType(fields VariableTypeFields) VariableType {
	return VariableType{
		name:       fields.Name,
		instance:   copyPointer(fields.Instance),
		customData: copyPointer(fields.CustomData),
	}
}

// Name returns name (section 2.53).
func (v VariableType) Name() IdentifierString50 {
	return v.name
}

// Instance returns a copy of instance (section 2.53), or nil if the field is
// absent.
func (v VariableType) Instance() *IdentifierString50 {
	return copyPointer(v.instance)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VariableType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VariableType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	VariableType{name: Available, instance: Main}
//
// The format may change between releases; do not parse it.
func (v VariableType) String() string {
	text := newClassText("VariableType")
	text.add("name", v.name.String())
	addOptional(text, "instance", v.instance)
	addOptional(text, "customData", v.customData)

	return text.String()
}
