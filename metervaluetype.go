package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MeterValueType)(nil)

const (
	// sampledValueField is the spec name of the field sampledValue.
	sampledValueField = "sampledValue"
	// sampledValueRule is the description of sampledValue in section 2.32,
	// with its cardinality.
	sampledValueRule = "Required. One or more measured values " +
		"[cardinality 1..*]"
)

// MeterValueTypeFields holds the validated fields of a [MeterValueType]
// (section 2.32). Build each field with its own constructor;
// [NewMeterValueType] checks them.
type MeterValueTypeFields struct {
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Timestamp
	// for measured value(s)."
	Timestamp DateTime
	// SampledValue is sampledValue, [SampledValueType], 1..* (section
	// 2.41). Spec: "Required. One or more measured values"
	SampledValue []SampledValueType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MeterValueType is the OCPP 2.0.1 class MeterValueType: "Collection of
// one or more sampled values in MeterValuesRequest and TransactionEvent.
// All sampled values in a MeterValue are sampled at the same point in
// time."
//
// Fields: timestamp (dateTime, 1..1), sampledValue ([SampledValueType],
// 1..*) and customData ([CustomDataType], 0..1).
//
// The zero value MeterValueType{} is not valid: it has no sampledValue.
//
// MeterValueType holds a list (sampledValue), so == does not compile for
// it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.32
// MeterValueType.
type MeterValueType struct {
	timestamp    DateTime
	sampledValue []SampledValueType
	customData   *CustomDataType
}

// NewMeterValueType creates a new [MeterValueType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - SampledValue has at least one item (section 2.32, cardinality 1..*).
//     An empty list wraps [ErrEmptyValue].
//   - Each item of SampledValue meets the rules of [SampledValueType]. The
//     Field of each error starts with "sampledValue[i].".
func NewMeterValueType(fields MeterValueTypeFields) (MeterValueType, error) {
	meterValue := MeterValueType{
		timestamp:    fields.Timestamp,
		sampledValue: cloneList(fields.SampledValue),
		customData:   copyPointer(fields.CustomData),
	}

	err := meterValue.validate()
	if err != nil {
		return MeterValueType{}, err
	}

	return meterValue, nil
}

// Timestamp returns timestamp (section 2.32).
func (m MeterValueType) Timestamp() DateTime {
	return m.timestamp
}

// SampledValue returns a copy of sampledValue (section 2.32). A change to
// the returned slice does not change the [MeterValueType].
func (m MeterValueType) SampledValue() []SampledValueType {
	return slices.Clone(m.sampledValue)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MeterValueType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MeterValueType] for debugging. It
// lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	MeterValueType{timestamp: 2026-01-02T03:04:05Z, sampledValue: [3 items]}
//
// The format may change between releases; do not parse it.
func (m MeterValueType) String() string {
	text := newClassText("MeterValueType")
	text.add("timestamp", m.timestamp.String())
	text.list(sampledValueField, len(m.sampledValue))
	addOptional(text, "customData", m.customData)

	return text.String()
}

// validate reports whether the [MeterValueType] meets the rules of section
// 2.32 and of its sampled values. It returns nil for every value from
// [NewMeterValueType]. For the zero value MeterValueType{}, it returns the
// *ValidationError of sampledValue, which wraps [ErrEmptyValue]. validate
// never panics.
func (m MeterValueType) validate() error {
	var errs []error

	if len(m.sampledValue) == noLength {
		errs = append(errs, emptyValue(
			sampledValueField,
			"SampledValueType",
			sampledValueRule,
			"Datatypes 2.32",
		))
	}

	errs = append(errs, classItems(sampledValueField, m.sampledValue))

	return errors.Join(errs...)
}
