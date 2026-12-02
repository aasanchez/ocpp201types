package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SetMonitoringResultType)(nil)

const (
	// setMonitoringResultSection is the section of Part 2 that defines
	// SetMonitoringResultType.
	setMonitoringResultSection = "Datatypes 2.43"
	// monitorIdRule is the description of id in section 2.43. It states
	// the rule that id is only returned when status is Accepted.
	monitorIdRule = "Optional. Id given to the VariableMonitor by the " +
		"Charging Station. The Id is only returned when status is " +
		"accepted. Installed VariableMonitors should have unique id’s but " +
		"the id’s of removed Installed monitors should have unique id’s " +
		"but the id’s of removed monitors MAY be reused."
)

// SetMonitoringResultTypeFields holds the validated fields of a
// [SetMonitoringResultType] (section 2.43). Build each field with its own
// constructor; [NewSetMonitoringResultType] checks them.
type SetMonitoringResultTypeFields struct {
	// Id is id, integer, 0..1. Spec: "Optional. Id given to the
	// VariableMonitor by the Charging Station. The Id is only returned when
	// status is accepted. Installed VariableMonitors should have unique
	// id’s but the id’s of removed Installed monitors should have unique
	// id’s but the id’s of removed monitors MAY be reused." Set it to nil
	// to leave the field absent.
	Id *Integer
	// Status is status, [SetMonitoringStatusEnumType], 1..1 (section
	// 3.77). Spec: "Required. Status is OK if a value could be returned.
	// Otherwise this will indicate the reason why a value could not be
	// returned."
	Status SetMonitoringStatusEnumType
	// Type is type, [MonitorEnumType], 1..1 (section 3.55). Spec:
	// "Required. The type of this monitor, e.g. a threshold, delta or
	// periodic monitor."
	Type MonitorEnumType
	// Severity is severity, integer, 1..1. Spec: "Required. The severity
	// that will be assigned to an event that is triggered by this monitor.
	// The severity range is 0-9, with 0 as the highest and 9 as the lowest
	// severity level." Section 2.43 then lists the meaning of each level,
	// from 0-Danger to 9-Debug.
	Severity Integer
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which status is returned."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which status is returned."
	Variable VariableType
	// StatusInfo is statusInfo, [StatusInfoType], 0..1 (section 2.47).
	// Spec: "Optional. Detailed status information." Set it to nil to leave
	// the field absent.
	StatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetMonitoringResultType is the OCPP 2.0.1 class SetMonitoringResultType:
// "Class to hold result of SetVariableMonitoring request." It is used by
// SetVariableMonitoringResponse.
//
// Fields: id (integer, 0..1), status ([SetMonitoringStatusEnumType],
// 1..1), type ([MonitorEnumType], 1..1), severity (integer, 1..1),
// component ([ComponentType], 1..1), variable ([VariableType], 1..1),
// statusInfo ([StatusInfoType], 0..1) and customData ([CustomDataType],
// 0..1).
//
// The zero value SetMonitoringResultType{} is not valid: it has no status
// and no type.
//
// Not checked, because a type cannot know it: whether the id of each
// installed monitor is unique. Section 2.43 does not say that id is
// required when status is Accepted, so an Accepted result without id is
// valid.
//
// Do not compare two SetMonitoringResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.43
// SetMonitoringResultType.
type SetMonitoringResultType struct {
	id          *Integer
	status      SetMonitoringStatusEnumType
	monitorType MonitorEnumType
	severity    Integer
	component   ComponentType
	variable    VariableType
	statusInfo  *StatusInfoType
	customData  *CustomDataType
}

// NewSetMonitoringResultType creates a new [SetMonitoringResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id is set only when Status is Accepted (section 2.43): "The Id is
//     only returned when status is accepted." It wraps [ErrInvalidValue].
//   - Status is a [SetMonitoringStatusEnumType] value (sections 2.43 and
//     3.77): "Required".
//   - Type is a [MonitorEnumType] value (sections 2.43 and 3.55):
//     "Required".
//   - Severity is 0 to 9: "The severity range is 0-9". Any other value
//     wraps [ErrInvalidValue].
//
// An empty enumeration value wraps [ErrEmptyValue]; any other value that is
// not in the enumeration wraps [ErrInvalidValue].
func NewSetMonitoringResultType(
	fields SetMonitoringResultTypeFields,
) (SetMonitoringResultType, error) {
	var idErr error
	if fields.Id != nil &&
		fields.Status != SetMonitoringStatusEnumTypeAccepted {
		idErr = invalidValue(
			"id",
			integerType,
			fields.Id.String(),
			monitorIdRule,
			setMonitoringResultSection,
		)
	}

	err := errors.Join(
		idErr,
		requiredEnum(
			"status",
			"SetMonitoringStatusEnumType",
			fields.Status,
			"Required. Status is OK if a value could be returned. "+
				"Otherwise this will indicate the reason why a value could "+
				"not be returned.",
			setMonitoringResultSection,
			"Enumerations 3.77",
		),
		checkMonitor(fields.Type, fields.Severity, setMonitoringResultSection),
	)
	if err != nil {
		return SetMonitoringResultType{}, err
	}

	return SetMonitoringResultType{
		id:          copyPointer(fields.Id),
		status:      fields.Status,
		monitorType: fields.Type,
		severity:    fields.Severity,
		component:   fields.Component,
		variable:    fields.Variable,
		statusInfo:  copyPointer(fields.StatusInfo),
		customData:  copyPointer(fields.CustomData),
	}, nil
}

// Id returns a copy of id (section 2.43), or nil if the field is absent.
// It is set only when status is Accepted.
func (s SetMonitoringResultType) Id() *Integer {
	return copyPointer(s.id)
}

// Status returns status (section 2.43).
func (s SetMonitoringResultType) Status() SetMonitoringStatusEnumType {
	return s.status
}

// Type returns type (section 2.43).
func (s SetMonitoringResultType) Type() MonitorEnumType {
	return s.monitorType
}

// Severity returns severity (section 2.43), 0 to 9.
func (s SetMonitoringResultType) Severity() Integer {
	return s.severity
}

// Component returns component (section 2.43).
func (s SetMonitoringResultType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.43).
func (s SetMonitoringResultType) Variable() VariableType {
	return s.variable
}

// StatusInfo returns a copy of statusInfo (section 2.43), or nil if the
// field is absent.
func (s SetMonitoringResultType) StatusInfo() *StatusInfoType {
	return copyPointer(s.statusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetMonitoringResultType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetMonitoringResultType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	SetMonitoringResultType{id: 7, status: Accepted, type: UpperThreshold,
//	severity: 5, component: ComponentType{name: EVSE},
//	variable: VariableType{name: Voltage}}
//
// The format may change between releases; do not parse it.
func (s SetMonitoringResultType) String() string {
	text := newClassText("SetMonitoringResultType")
	addOptional(text, "id", s.id)
	text.add("status", s.status.String())
	text.add(monitorTypeField, s.monitorType.String())
	text.add(severityField, s.severity.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "statusInfo", s.statusInfo)
	addOptional(text, "customData", s.customData)

	return text.String()
}
