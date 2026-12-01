package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*VariableAttributeType)(nil)

const (
	// variableAttributeSection is the section of Part 2 that defines
	// VariableAttributeType.
	variableAttributeSection = "Datatypes 2.50"
	// attributeEnumSection is the section of AttributeEnumType.
	attributeEnumSection = "Enumerations 3.2"
	// attributeEnumType is the spec name of AttributeEnumType.
	attributeEnumType = "AttributeEnumType"
	// mutabilitySection is the section of MutabilityEnumType.
	mutabilitySection = "Enumerations 3.58"
	// mutabilityType is the spec name of MutabilityEnumType.
	mutabilityType = "MutabilityEnumType"
	// attributeValueType is the type of the value of a variable
	// attribute in sections 2.26 and 2.50.
	attributeValueType = "string[0..2500]"
	// writeOnlyRule is the rule on value in section 2.50.
	writeOnlyRule = "Optional. Value of the attribute. May only be " +
		"omitted when mutability is set to 'WriteOnly'."
)

// VariableAttributeTypeFields holds the validated fields of a
// [VariableAttributeType] (section 2.50). Build each field with its own
// constructor; [NewVariableAttributeType] checks them.
type VariableAttributeTypeFields struct {
	// Type is type, [AttributeEnumType], 0..1 (section 3.2). Spec:
	// "Optional. Attribute: Actual, MinSet, MaxSet, etc. Defaults to Actual
	// if absent." Set it to nil to leave the field absent.
	Type *AttributeEnumType
	// Value is value, string[0..2500], 0..1. Spec: "Optional. Value of the
	// attribute. May only be omitted when mutability is set to 'WriteOnly'.
	// The Configuration Variable ReportingValueSize can be used to limit
	// GetVariableResult.attributeValue, VariableAttribute.value and
	// EventData.actualValue. The max size of these values will always
	// remain equal." Set it to nil to leave the field absent.
	Value *String2500
	// Mutability is mutability, [MutabilityEnumType], 0..1 (section 3.58).
	// Spec: "Optional. Defines the mutability of this attribute. Default is
	// ReadWrite when omitted." Set it to nil to leave the field absent.
	Mutability *MutabilityEnumType
	// Persistent is persistent, boolean, 0..1. Spec: "Optional. If true,
	// value will be persistent across system reboots or power down. Default
	// when omitted is false." Set it to nil to leave the field absent.
	Persistent *bool
	// Constant is constant, boolean, 0..1. Spec: "Optional. If true, value
	// that will never be changed by the Charging Station at runtime. Default
	// when omitted is false." Set it to nil to leave the field absent.
	Constant *bool
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VariableAttributeType is the OCPP 2.0.1 class VariableAttributeType:
// "Attribute data of a variable."
//
// Fields: type ([AttributeEnumType], 0..1), value (string[0..2500], 0..1),
// mutability ([MutabilityEnumType], 0..1), persistent (boolean, 0..1),
// constant (boolean, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value VariableAttributeType{} is not valid: it has no value,
// and its mutability is the default ReadWrite, not WriteOnly.
//
// Do not compare two VariableAttributeType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.50
// VariableAttributeType.
type VariableAttributeType struct {
	typ        *AttributeEnumType
	value      *String2500
	mutability *MutabilityEnumType
	persistent *bool
	constant   *bool
	customData *CustomDataType
}

// NewVariableAttributeType creates a new [VariableAttributeType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Type, when set, is an [AttributeEnumType] value (section 3.2).
//   - Mutability, when set, is a [MutabilityEnumType] value (section 3.58).
//   - Value is set unless Mutability is WriteOnly. Section 2.50: "May only
//     be omitted when mutability is set to 'WriteOnly'." An absent
//     Mutability is ReadWrite ("Default is ReadWrite when omitted"). The
//     error wraps [ErrEmptyValue].
//
// For an enumeration, an empty value wraps ErrEmptyValue; any other value
// that is not in the enumeration wraps [ErrInvalidValue].
func NewVariableAttributeType(
	fields VariableAttributeTypeFields,
) (VariableAttributeType, error) {
	attribute := VariableAttributeType{
		typ:        copyPointer(fields.Type),
		value:      copyPointer(fields.Value),
		mutability: copyPointer(fields.Mutability),
		persistent: copyPointer(fields.Persistent),
		constant:   copyPointer(fields.Constant),
		customData: copyPointer(fields.CustomData),
	}

	err := attribute.validate()
	if err != nil {
		return VariableAttributeType{}, err
	}

	return attribute, nil
}

// Type returns a copy of type (section 2.50), or nil if the field is
// absent. The spec default is Actual.
func (v VariableAttributeType) Type() *AttributeEnumType {
	return copyPointer(v.typ)
}

// Value returns a copy of value (section 2.50), or nil if the field is
// absent.
func (v VariableAttributeType) Value() *String2500 {
	return copyPointer(v.value)
}

// Mutability returns a copy of mutability (section 2.50), or nil if the
// field is absent. The spec default is ReadWrite.
func (v VariableAttributeType) Mutability() *MutabilityEnumType {
	return copyPointer(v.mutability)
}

// Persistent returns a copy of persistent (section 2.50), or nil if the
// field is absent. The spec default is false.
func (v VariableAttributeType) Persistent() *bool {
	return copyPointer(v.persistent)
}

// Constant returns a copy of constant (section 2.50), or nil if the field
// is absent. The spec default is false.
func (v VariableAttributeType) Constant() *bool {
	return copyPointer(v.constant)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VariableAttributeType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VariableAttributeType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	VariableAttributeType{type: Actual, value: 32, mutability: ReadOnly}
//
// The format may change between releases; do not parse it.
func (v VariableAttributeType) String() string {
	text := newClassText("VariableAttributeType")
	addOptional(text, "type", v.typ)
	addOptional(text, "value", v.value)
	addOptional(text, "mutability", v.mutability)
	addOptionalBool(text, "persistent", v.persistent)
	addOptionalBool(text, "constant", v.constant)
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VariableAttributeType] meets the rules of
// sections 2.50, 3.2 and 3.58. It returns nil for every value from
// [NewVariableAttributeType]. For the zero value VariableAttributeType{},
// it returns the *ValidationError of value, which wraps [ErrEmptyValue].
// validate never panics.
func (v VariableAttributeType) validate() error {
	errs := []error{
		optionalEnum("type", attributeEnumType, v.typ, attributeEnumSection),
		optionalEnum(
			"mutability", mutabilityType, v.mutability, mutabilitySection,
		),
	}

	writeOnly := v.mutability != nil &&
		*v.mutability == MutabilityEnumTypeWriteOnly
	if v.value == nil && !writeOnly {
		errs = append(errs, emptyValue(
			"value",
			attributeValueType,
			writeOnlyRule,
			variableAttributeSection,
		))
	}

	return errors.Join(errs...)
}
