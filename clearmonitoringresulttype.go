package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearMonitoringResultType)(nil)

// ClearMonitoringResultTypeFields holds the validated fields of a
// [ClearMonitoringResultType] (section 2.15). Build each field with its own
// constructor; [NewClearMonitoringResultType] checks them.
type ClearMonitoringResultTypeFields struct {
	// Status is status, [ClearMonitoringStatusEnumType], 1..1 (section
	// 3.20). Spec: "Required. Result of the clear request for this monitor,
	// identified by its Id."
	Status ClearMonitoringStatusEnumType
	// Id is id, integer, 1..1. Spec: "Required. Id of the monitor of which
	// a clear was requested."
	Id Integer
	// StatusInfo is statusInfo, [StatusInfoType], 0..1 (section 2.47).
	// Spec: "Optional. Detailed status information." Set it to nil to leave
	// the field absent.
	StatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ClearMonitoringResultType is the OCPP 2.0.1 class
// ClearMonitoringResultType. Section 2.15 gives it no description; it is
// used by ClearVariableMonitoringResponse.
//
// Fields: status ([ClearMonitoringStatusEnumType], 1..1), id (integer,
// 1..1), statusInfo ([StatusInfoType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value ClearMonitoringResultType{} is not valid: it has no
// status.
//
// Do not compare two ClearMonitoringResultType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.15
// ClearMonitoringResultType.
type ClearMonitoringResultType struct {
	status     ClearMonitoringStatusEnumType
	id         Integer
	statusInfo *StatusInfoType
	customData *CustomDataType
}

// NewClearMonitoringResultType creates a new [ClearMonitoringResultType]
// from validated fields.
//
// It returns a [*ValidationError] for the field "status" if:
//   - Status is not a [ClearMonitoringStatusEnumType] value (sections 2.15
//     and 3.20): "Required". An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
func NewClearMonitoringResultType(
	fields ClearMonitoringResultTypeFields,
) (ClearMonitoringResultType, error) {
	err := requiredEnum(
		"status",
		"ClearMonitoringStatusEnumType",
		fields.Status,
		"Required. Result of the clear request for this monitor, "+
			"identified by its Id.",
		"Datatypes 2.15",
		"Enumerations 3.20",
	)
	if err != nil {
		return ClearMonitoringResultType{}, err
	}

	return ClearMonitoringResultType{
		status:     fields.Status,
		id:         fields.Id,
		statusInfo: copyPointer(fields.StatusInfo),
		customData: copyPointer(fields.CustomData),
	}, nil
}

// Status returns status (section 2.15).
func (c ClearMonitoringResultType) Status() ClearMonitoringStatusEnumType {
	return c.status
}

// Id returns id (section 2.15).
func (c ClearMonitoringResultType) Id() Integer {
	return c.id
}

// StatusInfo returns a copy of statusInfo (section 2.15), or nil if the
// field is absent.
func (c ClearMonitoringResultType) StatusInfo() *StatusInfoType {
	return copyPointer(c.statusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ClearMonitoringResultType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ClearMonitoringResultType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	ClearMonitoringResultType{status: Accepted, id: 1}
//
// The format may change between releases; do not parse it.
func (c ClearMonitoringResultType) String() string {
	text := newClassText("ClearMonitoringResultType")
	text.add("status", c.status.String())
	text.add("id", c.id.String())
	addOptional(text, "statusInfo", c.statusInfo)
	addOptional(text, "customData", c.customData)

	return text.String()
}
