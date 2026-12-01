//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*StatusInfoType)(nil)

// StatusInfoTypeFields holds the validated fields of a [StatusInfoType]
// (section 2.47). Build each field with its own constructor;
// [NewStatusInfoType] copies them.
type StatusInfoTypeFields struct {
	// ReasonCode is reasonCode, string[0..20], 1..1. Spec: "Required. A
	// predefined code for the reason why the status is returned in this
	// response. The string is case- insensitive."
	ReasonCode String20
	// AdditionalInfo is additionalInfo, string[0..512], 0..1. Spec:
	// "Optional. Additional text to provide detailed information." Set it
	// to nil to leave the field absent.
	AdditionalInfo *String512
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// StatusInfoType is the OCPP 2.0.1 class StatusInfoType: "Element providing
// more information about the status."
//
// Fields: reasonCode (string[0..20], 1..1), additionalInfo (string[0..512],
// 0..1) and customData ([CustomDataType], 0..1).
//
// Section 2.47 says that reasonCode is case-insensitive, but its type is
// string[0..20], which is case-sensitive. To compare two reason codes as
// the spec does, use strings.EqualFold on their values.
//
// Do not compare two StatusInfoType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.47
// StatusInfoType.
type StatusInfoType struct {
	reasonCode     String20
	additionalInfo *String512
	customData     *CustomDataType
}

// NewStatusInfoType creates a new [StatusInfoType] from validated fields. It
// cannot fail: section 2.47 states no rule beyond the types of the fields,
// which their constructors check.
func NewStatusInfoType(fields StatusInfoTypeFields) StatusInfoType {
	return StatusInfoType{
		reasonCode:     fields.ReasonCode,
		additionalInfo: copyPointer(fields.AdditionalInfo),
		customData:     copyPointer(fields.CustomData),
	}
}

// ReasonCode returns reasonCode (section 2.47).
func (s StatusInfoType) ReasonCode() String20 {
	return s.reasonCode
}

// AdditionalInfo returns a copy of additionalInfo (section 2.47), or nil if
// the field is absent.
func (s StatusInfoType) AdditionalInfo() *String512 {
	return copyPointer(s.additionalInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s StatusInfoType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [StatusInfoType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	StatusInfoType{reasonCode: InvalidValue, additionalInfo: Unknown EVSE}
//
// The format may change between releases; do not parse it.
func (s StatusInfoType) String() string {
	text := newClassText("StatusInfoType")
	text.add("reasonCode", s.reasonCode.String())
	addOptional(text, "additionalInfo", s.additionalInfo)
	addOptional(text, "customData", s.customData)

	return text.String()
}
