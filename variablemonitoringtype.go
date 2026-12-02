package ocpp201types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*VariableMonitoringType)(nil)

const (
	// transactionField is the spec name of the field transaction of a
	// monitor.
	transactionField = "transaction"
	// variableMonitoringSection is the section of Part 2 that defines
	// VariableMonitoringType.
	variableMonitoringSection = "Datatypes 2.52"
	// monitorTypeField is the spec name of the field type of a monitor.
	monitorTypeField = "type"
	// monitorType is the spec name of MonitorEnumType.
	monitorType = "MonitorEnumType"
	// monitorSection is the section of MonitorEnumType.
	monitorSection = "Enumerations 3.55"
	// monitorTypeRule is the description of type in sections 2.42, 2.43
	// and 2.52.
	monitorTypeRule = "Required. The type of this monitor, e.g. a " +
		"threshold, delta or periodic monitor."
	// severityField is the spec name of the field severity.
	severityField = "severity"
	// severityRule is the start of the description of severity in sections
	// 2.42, 2.43 and 2.52. It states the range 0 to 9. The rest of the
	// description gives the meaning of each level.
	severityRule = "Required. The severity that will be assigned to an " +
		"event that is triggered by this monitor. The severity range is " +
		"0-9, with 0 as the highest and 9 as the lowest severity level."
	// minSeverity and maxSeverity are the range of severity.
	minSeverity = 0
	maxSeverity = 9
)

// VariableMonitoringTypeFields holds the validated fields of a
// [VariableMonitoringType] (section 2.52). Build each field with its own
// constructor; [NewVariableMonitoringType] checks them.
type VariableMonitoringTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Identifies the monitor."
	Id Integer
	// Transaction is transaction, boolean, 1..1. Spec: "Required. Monitor
	// only active when a transaction is ongoing on a component relevant to
	// this transaction."
	Transaction bool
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
	// severity level." Section 2.52 then lists the meaning of each level,
	// from 0-Danger to 9-Debug.
	Severity Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VariableMonitoringType is the OCPP 2.0.1 class VariableMonitoringType: "A
// monitoring setting for a variable." It is used by [MonitoringDataType].
//
// Fields: id (integer, 1..1), transaction (boolean, 1..1), value (decimal,
// 1..1), type ([MonitorEnumType], 1..1), severity (integer, 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value VariableMonitoringType{} is not valid: it has no type.
//
// Do not compare two VariableMonitoringType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.52
// VariableMonitoringType.
type VariableMonitoringType struct {
	id          Integer
	transaction bool
	value       Decimal
	monitorType MonitorEnumType
	severity    Integer
	customData  *CustomDataType
}

// NewVariableMonitoringType creates a new [VariableMonitoringType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Type is a [MonitorEnumType] value (sections 2.52 and 3.55):
//     "Required". An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Severity is 0 to 9: "The severity range is 0-9". Any other value
//     wraps [ErrInvalidValue].
func NewVariableMonitoringType(
	fields VariableMonitoringTypeFields,
) (VariableMonitoringType, error) {
	monitoring := VariableMonitoringType{
		id:          fields.Id,
		transaction: fields.Transaction,
		value:       fields.Value,
		monitorType: fields.Type,
		severity:    fields.Severity,
		customData:  copyPointer(fields.CustomData),
	}

	err := monitoring.validate()
	if err != nil {
		return VariableMonitoringType{}, err
	}

	return monitoring, nil
}

// Id returns id (section 2.52).
func (v VariableMonitoringType) Id() Integer {
	return v.id
}

// Transaction returns transaction (section 2.52).
func (v VariableMonitoringType) Transaction() bool {
	return v.transaction
}

// Value returns value (section 2.52).
func (v VariableMonitoringType) Value() Decimal {
	return v.value
}

// Type returns type (section 2.52).
func (v VariableMonitoringType) Type() MonitorEnumType {
	return v.monitorType
}

// Severity returns severity (section 2.52), 0 to 9.
func (v VariableMonitoringType) Severity() Integer {
	return v.severity
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VariableMonitoringType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VariableMonitoringType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	VariableMonitoringType{id: 1, transaction: false, value: 230,
//	type: UpperThreshold, severity: 5}
//
// The format may change between releases; do not parse it.
func (v VariableMonitoringType) String() string {
	text := newClassText("VariableMonitoringType")
	text.add("id", v.id.String())
	text.add(transactionField, strconv.FormatBool(v.transaction))
	text.add("value", v.value.String())
	text.add(monitorTypeField, v.monitorType.String())
	text.add(severityField, v.severity.String())
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VariableMonitoringType] meets the rules of
// section 2.52. It returns nil for every value from
// [NewVariableMonitoringType]. For the zero value VariableMonitoringType{},
// it returns the *ValidationError of type, which wraps [ErrEmptyValue].
// validate never panics.
func (v VariableMonitoringType) validate() error {
	return checkMonitor(v.monitorType, v.severity, variableMonitoringSection)
}

// checkMonitor checks the fields type and severity that sections 2.42,
// 2.43 and 2.52 share: type is a [MonitorEnumType] value and severity is 0
// to 9. section is the section of the class.
func checkMonitor(
	monitor MonitorEnumType,
	severity Integer,
	section string,
) error {
	return errors.Join(
		requiredEnum(
			monitorTypeField,
			monitorType,
			monitor,
			monitorTypeRule,
			section,
			monitorSection,
		),
		integerRange(
			severityField,
			integerType,
			severityRule,
			section,
			&severity,
			minSeverity,
			maxSeverity,
		),
	)
}
