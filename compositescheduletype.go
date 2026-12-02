package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CompositeScheduleType)(nil)

const (
	// compositeScheduleSection is the section of Part 2 that defines
	// CompositeScheduleType.
	compositeScheduleSection = "Datatypes 2.18"
	// compositePeriodRule is the description of chargingSchedulePeriod in
	// section 2.18, with its cardinality.
	compositePeriodRule = "Required. List of ChargingSchedulePeriod " +
		"elements defining maximum power or current usage over time. " +
		"[cardinality 1..*]"
)

// CompositeScheduleTypeFields holds the validated fields of a
// [CompositeScheduleType] (section 2.18). Build each field with its own
// constructor; [NewCompositeScheduleType] checks them.
type CompositeScheduleTypeFields struct {
	// EvseId is evseId, integer, 1..1. Spec: "Required. The ID of the EVSE
	// for which the schedule is requested. When evseid=0, the Charging
	// Station calculated the expected consumption for the grid
	// connection."
	EvseId Integer
	// Duration is duration, integer, 1..1. Spec: "Required. Duration of the
	// schedule in seconds."
	Duration Integer
	// ScheduleStart is scheduleStart, dateTime, 1..1. Spec: "Required. Date
	// and time at which the schedule becomes active. All time measurements
	// within the schedule are relative to this timestamp."
	ScheduleStart DateTime
	// ChargingRateUnit is chargingRateUnit, [ChargingRateUnitEnumType],
	// 1..1 (section 3.15). Spec: "Required. The unit of measure Limit is
	// expressed in."
	ChargingRateUnit ChargingRateUnitEnumType
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// [ChargingSchedulePeriodType], 1..* (section 2.11). Spec: "Required.
	// List of ChargingSchedulePeriod elements defining maximum power or
	// current usage over time."
	ChargingSchedulePeriod []ChargingSchedulePeriodType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CompositeScheduleType is the OCPP 2.0.1 class CompositeScheduleType.
// Section 2.18 gives it no description; it is used by
// GetCompositeScheduleResponse.
//
// Fields: evseId (integer, 1..1), duration (integer, 1..1), scheduleStart
// (dateTime, 1..1), chargingRateUnit ([ChargingRateUnitEnumType], 1..1),
// chargingSchedulePeriod ([ChargingSchedulePeriodType], 1..*) and
// customData ([CustomDataType], 0..1).
//
// The zero value CompositeScheduleType{} is not valid: it has no
// chargingRateUnit and no chargingSchedulePeriod.
//
// Not checked, because section 2.18 states no rule for it: the range of
// evseId (0 means the grid connection).
//
// CompositeScheduleType holds a list (chargingSchedulePeriod), so == does
// not compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.18
// CompositeScheduleType.
type CompositeScheduleType struct {
	evseId                 Integer
	duration               Integer
	scheduleStart          DateTime
	chargingRateUnit       ChargingRateUnitEnumType
	chargingSchedulePeriod []ChargingSchedulePeriodType
	customData             *CustomDataType
}

// NewCompositeScheduleType creates a new [CompositeScheduleType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingRateUnit is a [ChargingRateUnitEnumType] value (sections
//     2.18 and 3.15): "Required". An empty value wraps [ErrEmptyValue];
//     any other value wraps [ErrInvalidValue].
//   - ChargingSchedulePeriod has at least one item (section 2.18,
//     cardinality 1..*). An empty list wraps [ErrEmptyValue].
//
// The items of ChargingSchedulePeriod need no check: every
// [ChargingSchedulePeriodType] from [NewChargingSchedulePeriodType], and
// the zero value, is valid.
func NewCompositeScheduleType(
	fields CompositeScheduleTypeFields,
) (CompositeScheduleType, error) {
	var periodErr error
	if len(fields.ChargingSchedulePeriod) == noLength {
		periodErr = emptyValue(
			chargingSchedulePeriodField,
			chargingSchedulePeriodType,
			compositePeriodRule,
			compositeScheduleSection,
		)
	}

	err := errors.Join(
		requiredChargingRateUnit(
			fields.ChargingRateUnit,
			compositeScheduleSection,
		),
		periodErr,
	)
	if err != nil {
		return CompositeScheduleType{}, err
	}

	return CompositeScheduleType{
		evseId:                 fields.EvseId,
		duration:               fields.Duration,
		scheduleStart:          fields.ScheduleStart,
		chargingRateUnit:       fields.ChargingRateUnit,
		chargingSchedulePeriod: cloneList(fields.ChargingSchedulePeriod),
		customData:             copyPointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 2.18). An evseId of 0 means the grid
// connection of the Charging Station.
func (c CompositeScheduleType) EvseId() Integer {
	return c.evseId
}

// Duration returns duration (section 2.18), in seconds.
func (c CompositeScheduleType) Duration() Integer {
	return c.duration
}

// ScheduleStart returns scheduleStart (section 2.18).
func (c CompositeScheduleType) ScheduleStart() DateTime {
	return c.scheduleStart
}

// ChargingRateUnit returns chargingRateUnit (section 2.18).
func (c CompositeScheduleType) ChargingRateUnit() ChargingRateUnitEnumType {
	return c.chargingRateUnit
}

// ChargingSchedulePeriod returns a copy of chargingSchedulePeriod (section
// 2.18). A change to the returned slice does not change the
// [CompositeScheduleType].
func (c CompositeScheduleType) ChargingSchedulePeriod() []ChargingSchedulePeriodType {
	return slices.Clone(c.chargingSchedulePeriod)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CompositeScheduleType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CompositeScheduleType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name, and a list only by its length. For example:
//
//	CompositeScheduleType{evseId: 1, duration: 3600,
//	scheduleStart: 2026-01-02T03:04:05Z, chargingRateUnit: W,
//	chargingSchedulePeriod: [1 item]}
//
// The format may change between releases; do not parse it.
func (c CompositeScheduleType) String() string {
	text := newClassText("CompositeScheduleType")
	text.add("evseId", c.evseId.String())
	text.add(durationField, c.duration.String())
	text.add("scheduleStart", c.scheduleStart.String())
	text.add(chargingRateUnitField, c.chargingRateUnit.String())
	text.list(chargingSchedulePeriodField, len(c.chargingSchedulePeriod))
	addOptional(text, "customData", c.customData)

	return text.String()
}
