package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SetVariableResultType)(nil)

const (
	// setVariableResultSection is the section of Part 2 that defines
	// SetVariableResultType.
	setVariableResultSection = "Datatypes 2.45"
	// setVariableStatusSection is the section of SetVariableStatusEnumType.
	setVariableStatusSection = "Enumerations 3.79"
	// setVariableStatusType is the spec name of SetVariableStatusEnumType.
	setVariableStatusType = "SetVariableStatusEnumType"
	// setVariableStatusRule is the description of attributeStatus in
	// section 2.45.
	setVariableStatusRule = "Required. Result status of setting the " +
		"variable."
)

// SetVariableResultTypeFields holds the validated fields of a
// [SetVariableResultType] (section 2.45). Build each field with its own
// constructor; [NewSetVariableResultType] checks them.
type SetVariableResultTypeFields struct {
	// AttributeType is attributeType, [AttributeEnumType], 0..1 (section
	// 3.2). Spec: "Optional. Type of attribute: Actual, Target, MinSet,
	// MaxSet. Default is Actual when omitted." Set it to nil to leave the
	// field absent.
	AttributeType *AttributeEnumType
	// AttributeStatus is attributeStatus, [SetVariableStatusEnumType], 1..1
	// (section 3.79). Spec: "Required. Result status of setting the
	// variable."
	AttributeStatus SetVariableStatusEnumType
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. The component for which result is returned."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. The variable for which the result is returned."
	Variable VariableType
	// AttributeStatusInfo is attributeStatusInfo, [StatusInfoType], 0..1
	// (section 2.47). Spec: "Optional. Detailed attribute status
	// information." Set it to nil to leave the field absent.
	AttributeStatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetVariableResultType is the OCPP 2.0.1 class SetVariableResultType.
// Section 2.45 gives it no description; it is used by
// SetVariablesResponse.
//
// Fields: attributeType ([AttributeEnumType], 0..1), attributeStatus
// ([SetVariableStatusEnumType], 1..1), component ([ComponentType], 1..1),
// variable ([VariableType], 1..1), attributeStatusInfo ([StatusInfoType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value SetVariableResultType{} is not valid: it has no
// attributeStatus.
//
// Do not compare two SetVariableResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.45
// SetVariableResultType.
type SetVariableResultType struct {
	attributeType       *AttributeEnumType
	attributeStatus     SetVariableStatusEnumType
	component           ComponentType
	variable            VariableType
	attributeStatusInfo *StatusInfoType
	customData          *CustomDataType
}

// NewSetVariableResultType creates a new [SetVariableResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - AttributeType, when set, is an [AttributeEnumType] value (section
//     3.2).
//   - AttributeStatus is "Required" and is a [SetVariableStatusEnumType]
//     value (sections 2.45 and 3.79).
//
// An empty value wraps [ErrEmptyValue]; any other value that is not in the
// enumeration wraps [ErrInvalidValue].
func NewSetVariableResultType(
	fields SetVariableResultTypeFields,
) (SetVariableResultType, error) {
	err := errors.Join(
		optionalEnum(
			"attributeType",
			attributeEnumType,
			fields.AttributeType,
			attributeEnumSection,
		),
		requiredEnum(
			"attributeStatus",
			setVariableStatusType,
			fields.AttributeStatus,
			setVariableStatusRule,
			setVariableResultSection,
			setVariableStatusSection,
		),
	)
	if err != nil {
		return SetVariableResultType{}, err
	}

	return SetVariableResultType{
		attributeType:       copyPointer(fields.AttributeType),
		attributeStatus:     fields.AttributeStatus,
		component:           fields.Component,
		variable:            fields.Variable,
		attributeStatusInfo: copyPointer(fields.AttributeStatusInfo),
		customData:          copyPointer(fields.CustomData),
	}, nil
}

// AttributeType returns a copy of attributeType (section 2.45), or nil if
// the field is absent. The spec default is Actual.
func (s SetVariableResultType) AttributeType() *AttributeEnumType {
	return copyPointer(s.attributeType)
}

// AttributeStatus returns attributeStatus (section 2.45).
func (s SetVariableResultType) AttributeStatus() SetVariableStatusEnumType {
	return s.attributeStatus
}

// Component returns component (section 2.45).
func (s SetVariableResultType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.45).
func (s SetVariableResultType) Variable() VariableType {
	return s.variable
}

// AttributeStatusInfo returns a copy of attributeStatusInfo (section 2.45),
// or nil if the field is absent.
func (s SetVariableResultType) AttributeStatusInfo() *StatusInfoType {
	return copyPointer(s.attributeStatusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetVariableResultType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetVariableResultType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	SetVariableResultType{attributeStatus: RebootRequired,
//		component: ComponentType{name: OCPPCommCtrlr},
//		variable: VariableType{name: HeartbeatInterval}}
//
// The format may change between releases; do not parse it.
func (s SetVariableResultType) String() string {
	text := newClassText("SetVariableResultType")
	addOptional(text, "attributeType", s.attributeType)
	text.add("attributeStatus", s.attributeStatus.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "attributeStatusInfo", s.attributeStatusInfo)
	addOptional(text, "customData", s.customData)

	return text.String()
}
