package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MonitoringDataType)(nil)

const (
	// variableMonitoringField is the spec name of the field
	// variableMonitoring.
	variableMonitoringField = "variableMonitoring"
	// variableMonitoringRule is the description of variableMonitoring in
	// section 2.34, with its cardinality.
	variableMonitoringRule = "Required. List of monitors for this " +
		"Component-Variable pair. [cardinality 1..*]"
)

// MonitoringDataTypeFields holds the validated fields of a
// [MonitoringDataType] (section 2.34). Build each field with its own
// constructor; [NewMonitoringDataType] checks them.
type MonitoringDataTypeFields struct {
	// Component is component, [ComponentType], 1..1 (section 2.16). Spec:
	// "Required. Component for which monitoring report was requested."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.53). Spec:
	// "Required. Variable for which monitoring report was requested."
	Variable VariableType
	// VariableMonitoring is variableMonitoring, [VariableMonitoringType],
	// 1..* (section 2.52). Spec: "Required. List of monitors for this
	// Component-Variable pair."
	VariableMonitoring []VariableMonitoringType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MonitoringDataType is the OCPP 2.0.1 class MonitoringDataType: "Class to
// hold parameters of SetVariableMonitoring request." It is used by
// NotifyMonitoringReportRequest.
//
// Fields: component ([ComponentType], 1..1), variable ([VariableType],
// 1..1), variableMonitoring ([VariableMonitoringType], 1..*) and
// customData ([CustomDataType], 0..1).
//
// The zero value MonitoringDataType{} is not valid: it has no
// variableMonitoring.
//
// MonitoringDataType holds a list (variableMonitoring), so == does not
// compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.34
// MonitoringDataType.
type MonitoringDataType struct {
	component          ComponentType
	variable           VariableType
	variableMonitoring []VariableMonitoringType
	customData         *CustomDataType
}

// NewMonitoringDataType creates a new [MonitoringDataType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - VariableMonitoring has at least one item (section 2.34, cardinality
//     1..*). An empty list wraps [ErrEmptyValue].
//   - Each item of VariableMonitoring meets the rules of
//     [VariableMonitoringType]. The Field of each error starts with
//     "variableMonitoring[i].".
func NewMonitoringDataType(
	fields MonitoringDataTypeFields,
) (MonitoringDataType, error) {
	var emptyErr error
	if len(fields.VariableMonitoring) == noLength {
		emptyErr = emptyValue(
			variableMonitoringField,
			"VariableMonitoringType",
			variableMonitoringRule,
			"Datatypes 2.34",
		)
	}

	err := errors.Join(
		emptyErr,
		classItems(variableMonitoringField, fields.VariableMonitoring),
	)
	if err != nil {
		return MonitoringDataType{}, err
	}

	return MonitoringDataType{
		component:          fields.Component,
		variable:           fields.Variable,
		variableMonitoring: cloneList(fields.VariableMonitoring),
		customData:         copyPointer(fields.CustomData),
	}, nil
}

// Component returns component (section 2.34).
func (m MonitoringDataType) Component() ComponentType {
	return m.component
}

// Variable returns variable (section 2.34).
func (m MonitoringDataType) Variable() VariableType {
	return m.variable
}

// VariableMonitoring returns a copy of variableMonitoring (section 2.34).
// A change to the returned slice does not change the [MonitoringDataType].
func (m MonitoringDataType) VariableMonitoring() []VariableMonitoringType {
	return slices.Clone(m.variableMonitoring)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MonitoringDataType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MonitoringDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	MonitoringDataType{component: ComponentType{name: EVSE},
//	variable: VariableType{name: Power}, variableMonitoring: [2 items]}
//
// The format may change between releases; do not parse it.
func (m MonitoringDataType) String() string {
	text := newClassText("MonitoringDataType")
	text.add("component", m.component.String())
	text.add("variable", m.variable.String())
	text.list(variableMonitoringField, len(m.variableMonitoring))
	addOptional(text, "customData", m.customData)

	return text.String()
}
