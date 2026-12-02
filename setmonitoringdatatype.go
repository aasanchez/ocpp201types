package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SetMonitoringDataType)(nil)

// SetMonitoringDataTypeFields holds the validated fields of a
// [SetMonitoringDataType] (section 2.42). Build each field with its own
// constructor; [NewSetMonitoringDataType] checks them.
type SetMonitoringDataTypeFields struct {
	// Id is id, integer, 0..1. Spec: "Optional. An id SHALL only be given
	// to replace an existing monitor. The Charging Station handles the
	// generation of id’s for new monitors." Set it to nil to leave the
	// field absent.
	Id *Integer
	// Transaction is transaction, boolean, 0..1. Spec: "Optional. Monitor
	// only active when a transaction is ongoing on a component relevant to
	// this transaction. Default = false." Set it to nil to leave the field
	// absent.
	Transaction *bool
	// Value is value, decimal, 1..1. Spec: "Required. Value for threshold
	// or delta monitoring. For Periodic or PeriodicClockAligned this is the
	// interval in seconds."
	Value Decimal
	// Type is type, [MonitorEnumType], 1..1 (section 3.55). Spec:
	// "Required. The type of this monitor, e.g. a threshold, delta or
	// periodic monitor."
	Type MonitorEnumType
	// Severity is severity, integer, 1..1. Spec: "Required. The severity
	// that will be assigned to an event that is triggered by this monitor.
	// The severity range is 0-9, with 0 as the highest and 9 as the lowest
	// severity level." Section 2.42 then lists the meaning of each level,
	// from 0-Danger to 9-Debug.
	Severity Integer
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which monitor is set."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which monitor is set."
	Variable VariableType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetMonitoringDataType is the OCPP 2.0.1 class SetMonitoringDataType:
// "Class to hold parameters of SetVariableMonitoring request." It is used
// by SetVariableMonitoringRequest.
//
// Fields: id (integer, 0..1), transaction (boolean, 0..1), value (decimal,
// 1..1), type ([MonitorEnumType], 1..1), severity (integer, 1..1),
// component ([ComponentType], 1..1), variable ([VariableType], 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value SetMonitoringDataType{} is not valid: it has no type.
//
// Not checked, because a type cannot know it: whether id names an existing
// monitor ("An id SHALL only be given to replace an existing monitor").
//
// Do not compare two SetMonitoringDataType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.42
// SetMonitoringDataType.
type SetMonitoringDataType struct {
	id          *Integer
	transaction *bool
	value       Decimal
	monitorType MonitorEnumType
	severity    Integer
	component   ComponentType
	variable    VariableType
	customData  *CustomDataType
}

// NewSetMonitoringDataType creates a new [SetMonitoringDataType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Type is a [MonitorEnumType] value (sections 2.42 and 3.55):
//     "Required". An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Severity is 0 to 9: "The severity range is 0-9". Any other value
//     wraps [ErrInvalidValue].
func NewSetMonitoringDataType(
	fields SetMonitoringDataTypeFields,
) (SetMonitoringDataType, error) {
	err := checkMonitor(fields.Type, fields.Severity, "Datatypes 2.42")
	if err != nil {
		return SetMonitoringDataType{}, err
	}

	return SetMonitoringDataType{
		id:          copyPointer(fields.Id),
		transaction: copyPointer(fields.Transaction),
		value:       fields.Value,
		monitorType: fields.Type,
		severity:    fields.Severity,
		component:   fields.Component,
		variable:    fields.Variable,
		customData:  copyPointer(fields.CustomData),
	}, nil
}

// Id returns a copy of id (section 2.42), or nil if the field is absent.
func (s SetMonitoringDataType) Id() *Integer {
	return copyPointer(s.id)
}

// Transaction returns a copy of transaction (section 2.42), or nil if the
// field is absent. Section 2.42 gives the default false.
func (s SetMonitoringDataType) Transaction() *bool {
	return copyPointer(s.transaction)
}

// Value returns value (section 2.42).
func (s SetMonitoringDataType) Value() Decimal {
	return s.value
}

// Type returns type (section 2.42).
func (s SetMonitoringDataType) Type() MonitorEnumType {
	return s.monitorType
}

// Severity returns severity (section 2.42), 0 to 9.
func (s SetMonitoringDataType) Severity() Integer {
	return s.severity
}

// Component returns component (section 2.42).
func (s SetMonitoringDataType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.42).
func (s SetMonitoringDataType) Variable() VariableType {
	return s.variable
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetMonitoringDataType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetMonitoringDataType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	SetMonitoringDataType{value: 230, type: UpperThreshold, severity: 5,
//	component: ComponentType{name: EVSE}, variable: VariableType{name:
//	Voltage}}
//
// The format may change between releases; do not parse it.
func (s SetMonitoringDataType) String() string {
	text := newClassText("SetMonitoringDataType")
	addOptional(text, "id", s.id)
	addOptionalBool(text, transactionField, s.transaction)
	text.add("value", s.value.String())
	text.add(monitorTypeField, s.monitorType.String())
	text.add(severityField, s.severity.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "customData", s.customData)

	return text.String()
}
