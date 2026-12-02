//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*UnitOfMeasureType)(nil)

// UnitOfMeasureTypeFields holds the validated fields of a
// [UnitOfMeasureType] (section 2.49). Build each field with its own
// constructor.
type UnitOfMeasureTypeFields struct {
	// Unit is unit, string[0..20], 0..1. Spec: "Optional. Unit of the
	// value. Default = "Wh" if the (default) measurand is an "Energy" type.
	// This field SHALL use a value from the list Standardized Units of
	// Measurements in Part 2 Appendices. If an applicable unit is available
	// in that list, otherwise a "custom" unit might be used." Set it to nil
	// to leave the field absent.
	Unit *String20
	// Multiplier is multiplier, integer, 0..1. Spec (errata 2026-09, item
	// 2.17): "Optional. Multiplier, this value represents the exponent to
	// base 10. I.e. multiplier 3 means 10 raised to the 3rd power. Default
	// is 0. The multiplier only multiplies the value of the measurand. It
	// does not specify a conversion between units, for example, from kW to
	// W." Set it to nil to leave the field absent.
	Multiplier *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// UnitOfMeasureType is the OCPP 2.0.1 class UnitOfMeasureType: "Represents
// a UnitOfMeasure with a multiplier"
//
// Fields: unit (string[0..20], 0..1), multiplier (integer, 0..1) and
// customData ([CustomDataType], 0..1).
//
// Section 2.49 allows a "custom" unit when the list of standardized units
// has none that applies, so unit is not checked against that list. Every
// UnitOfMeasureType, including the zero value UnitOfMeasureType{}, is
// valid.
//
// Do not compare two UnitOfMeasureType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.49
// UnitOfMeasureType, with errata 2026-09, item 2.17.
type UnitOfMeasureType struct {
	unit       *String20
	multiplier *Integer
	customData *CustomDataType
}

// NewUnitOfMeasureType creates a new [UnitOfMeasureType] from validated
// fields (section 2.49). It cannot fail: section 2.49 states no rule that a
// type library can check beyond the field types.
func NewUnitOfMeasureType(fields UnitOfMeasureTypeFields) UnitOfMeasureType {
	return UnitOfMeasureType{
		unit:       copyPointer(fields.Unit),
		multiplier: copyPointer(fields.Multiplier),
		customData: copyPointer(fields.CustomData),
	}
}

// Unit returns a copy of unit (section 2.49), or nil if the field is
// absent.
func (u UnitOfMeasureType) Unit() *String20 {
	return copyPointer(u.unit)
}

// Multiplier returns a copy of multiplier (section 2.49), or nil if the
// field is absent. The spec default is 0.
func (u UnitOfMeasureType) Multiplier() *Integer {
	return copyPointer(u.multiplier)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (u UnitOfMeasureType) CustomData() *CustomDataType {
	return copyPointer(u.customData)
}

// String returns a text form of the [UnitOfMeasureType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	UnitOfMeasureType{unit: W, multiplier: 3}
//
// The format may change between releases; do not parse it.
func (u UnitOfMeasureType) String() string {
	text := newClassText("UnitOfMeasureType")
	addOptional(text, "unit", u.unit)
	addOptional(text, "multiplier", u.multiplier)
	addOptional(text, "customData", u.customData)

	return text.String()
}
