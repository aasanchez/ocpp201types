package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DataEnumType("")

// DataEnumType is the OCPP 2.0.1 enumeration DataEnumType.
//
// Part 2 says that DataEnumType is used by:
// Common:VariableCharacteristicsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.26
// DataEnumType.
type DataEnumType string

// [DataEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.26.
const (
	// DataEnumTypeString is "string": "This variable is of the type string."
	DataEnumTypeString DataEnumType = "string"
	// DataEnumTypeDecimal is "decimal": "This variable is of the type
	// decimal."
	DataEnumTypeDecimal DataEnumType = "decimal"
	// DataEnumTypeInteger is "integer": "This variable is of the type
	// integer."
	DataEnumTypeInteger DataEnumType = "integer"
	// DataEnumTypeDateTime is "dateTime": "DateTime following the [RFC3339]
	// specification."
	DataEnumTypeDateTime DataEnumType = "dateTime"
	// DataEnumTypeBoolean is "boolean": "This variable is of the type
	// boolean."
	DataEnumTypeBoolean DataEnumType = "boolean"
	// DataEnumTypeOptionList is "OptionList": "Supported/allowed values for a
	// single choice, enumerated, text variable."
	DataEnumTypeOptionList DataEnumType = "OptionList"
	// DataEnumTypeSequenceList is "SequenceList": "Supported/allowed values
	// for an ordered sequence variable."
	DataEnumTypeSequenceList DataEnumType = "SequenceList"
	// DataEnumTypeMemberList is "MemberList": "Supported/allowed values for a
	// mathematical set variable."
	DataEnumTypeMemberList DataEnumType = "MemberList"
)

// IsValid reports whether the value is one of the [DataEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.26.
func (d DataEnumType) IsValid() bool {
	switch d {
	case DataEnumTypeString,
		DataEnumTypeDecimal,
		DataEnumTypeInteger,
		DataEnumTypeDateTime,
		DataEnumTypeBoolean,
		DataEnumTypeOptionList,
		DataEnumTypeSequenceList,
		DataEnumTypeMemberList:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DataEnumType) String() string {
	return string(d)
}

// ParseDataEnumType returns the [DataEnumType] whose value is exactly input,
// as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.26. The
// match is case-sensitive and input is not trimmed. For example,
// ParseDataEnumType("string") returns DataEnumTypeString, but
// ParseDataEnumType("STRING") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DataEnumType values of section 3.26.
func ParseDataEnumType(
	input string,
) (DataEnumType, error) {
	return parseEnum[DataEnumType](
		input,
		"DataEnumType",
		"Enumerations 3.26",
	)
}
