//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ModemType)(nil)

// ModemTypeFields holds the validated fields of a [ModemType] (section
// 2.33). Build each field with its own constructor.
type ModemTypeFields struct {
	// Iccid is iccid, identifierString[0..20], 0..1. Spec: "Optional. This
	// contains the ICCID of the modem’s SIM card." Set it to nil to leave
	// the field absent.
	Iccid *IdentifierString20
	// Imsi is imsi, identifierString[0..20], 0..1. Spec: "Optional. This
	// contains the IMSI of the modem’s SIM card." Set it to nil to leave
	// the field absent.
	Imsi *IdentifierString20
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ModemType is the OCPP 2.0.1 class ModemType: "Defines parameters
// required for initiating and maintaining wireless communication with
// other devices."
//
// Fields: iccid (identifierString[0..20], 0..1), imsi
// (identifierString[0..20], 0..1) and customData ([CustomDataType], 0..1).
//
// Section 2.33 states no rule beyond the field types, so every
// ModemType, including the zero value ModemType{}, is valid.
//
// Do not compare two ModemType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.33 ModemType.
type ModemType struct {
	iccid      *IdentifierString20
	imsi       *IdentifierString20
	customData *CustomDataType
}

// NewModemType creates a new [ModemType] from validated fields (section
// 2.33). It cannot fail: section 2.33 states no rule beyond the field
// types, which the field constructors check.
func NewModemType(fields ModemTypeFields) ModemType {
	return ModemType{
		iccid:      copyPointer(fields.Iccid),
		imsi:       copyPointer(fields.Imsi),
		customData: copyPointer(fields.CustomData),
	}
}

// Iccid returns a copy of iccid (section 2.33), or nil if the field is
// absent.
func (m ModemType) Iccid() *IdentifierString20 {
	return copyPointer(m.iccid)
}

// Imsi returns a copy of imsi (section 2.33), or nil if the field is
// absent.
func (m ModemType) Imsi() *IdentifierString20 {
	return copyPointer(m.imsi)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m ModemType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [ModemType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	ModemType{iccid: 8931440400012345678, imsi: 204043000000001}
//
// The format may change between releases; do not parse it.
func (m ModemType) String() string {
	text := newClassText("ModemType")
	addOptional(text, "iccid", m.iccid)
	addOptional(text, "imsi", m.imsi)
	addOptional(text, "customData", m.customData)

	return text.String()
}
