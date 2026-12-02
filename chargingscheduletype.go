package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingScheduleType)(nil)

const (
	// chargingScheduleSection is the section of Part 2 that defines
	// ChargingScheduleType.
	chargingScheduleSection = "Datatypes 2.12"
	// durationField is the spec name of the field duration.
	durationField = "duration"
	// chargingRateUnitField is the spec name of the field chargingRateUnit.
	chargingRateUnitField = "chargingRateUnit"
	// chargingRateUnitType is the spec name of ChargingRateUnitEnumType.
	chargingRateUnitType = "ChargingRateUnitEnumType"
	// chargingRateUnitSection is the section of ChargingRateUnitEnumType.
	chargingRateUnitSection = "Enumerations 3.15"
	// chargingRateUnitRule is the description of chargingRateUnit in
	// sections 2.12 and 2.18.
	chargingRateUnitRule = "Required. The unit of measure Limit is " +
		"expressed in."
	// minChargingRateField is the spec name of the field minChargingRate.
	minChargingRateField = "minChargingRate"
	// chargingSchedulePeriodField is the spec name of the field
	// chargingSchedulePeriod.
	chargingSchedulePeriodField = "chargingSchedulePeriod"
	// chargingSchedulePeriodType is the spec name of
	// ChargingSchedulePeriodType.
	chargingSchedulePeriodType = "ChargingSchedulePeriodType"
	// schedulePeriodRule is the description of chargingSchedulePeriod in
	// section 2.12, with its cardinality.
	schedulePeriodRule = "Required. List of ChargingSchedulePeriod elements " +
		"defining maximum power or current usage over time. The maximum " +
		"number of periods, that is supported by the Charging Station, if " +
		"less than 1024, is set by device model variable " +
		"SmartChargingCtrlr.PeriodsPerSchedule. [cardinality 1..1024]"
)

// ChargingScheduleTypeFields holds the validated fields of a
// [ChargingScheduleType] (section 2.12). Build each field with its own
// constructor; [NewChargingScheduleType] checks them.
type ChargingScheduleTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Identifies the
	// ChargingSchedule."
	Id Integer
	// StartSchedule is startSchedule, dateTime, 0..1. Spec: "Optional.
	// Starting point of an absolute or recurring schedule." Set it to nil
	// to leave the field absent.
	StartSchedule *DateTime
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// charging schedule in seconds. If the duration is left empty, the last
	// period will continue indefinitely or until end of the transaction if
	// chargingProfilePurpose = TxProfile." Set it to nil to leave the field
	// absent.
	Duration *Integer
	// ChargingRateUnit is chargingRateUnit, [ChargingRateUnitEnumType],
	// 1..1 (section 3.15). Spec: "Required. The unit of measure Limit is
	// expressed in."
	ChargingRateUnit ChargingRateUnitEnumType
	// MinChargingRate is minChargingRate, decimal, 0..1. Spec: "Optional.
	// Minimum charging rate supported by the EV. The unit of measure is
	// defined by the chargingRateUnit. This parameter is intended to be
	// used by a local smart charging algorithm to optimize the power
	// allocation for in the case a charging process is inefficient at lower
	// charging rates. Accepts at most one digit fraction (e.g. 8.1)" Set it
	// to nil to leave the field absent.
	MinChargingRate *Decimal
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// [ChargingSchedulePeriodType], 1..1024 (section 2.11). Spec:
	// "Required. List of ChargingSchedulePeriod elements defining maximum
	// power or current usage over time. The maximum number of periods,
	// that is supported by the Charging Station, if less than 1024, is set
	// by device model variable SmartChargingCtrlr.PeriodsPerSchedule."
	ChargingSchedulePeriod []ChargingSchedulePeriodType
	// SalesTariff is salesTariff, [SalesTariffType], 0..1 (section 2.40).
	// Spec: "Optional. Sales tariff associated with this charging
	// schedule." Set it to nil to leave the field absent.
	SalesTariff *SalesTariffType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingScheduleType is the OCPP 2.0.1 class ChargingScheduleType:
// "Charging schedule structure defines a list of charging periods, as used
// in: GetCompositeSchedule.conf and ChargingProfile." It is used by
// [ChargingProfileType].
//
// Fields: id (integer, 1..1), startSchedule (dateTime, 0..1), duration
// (integer, 0..1), chargingRateUnit ([ChargingRateUnitEnumType], 1..1),
// minChargingRate (decimal, 0..1), chargingSchedulePeriod
// ([ChargingSchedulePeriodType], 1..1024), salesTariff ([SalesTariffType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingScheduleType{} is not valid: it has no
// chargingRateUnit and no chargingSchedulePeriod.
//
// Not checked, because a type cannot know it: the device model variable
// SmartChargingCtrlr.PeriodsPerSchedule, which can limit
// chargingSchedulePeriod to fewer than 1024 items. Rules on the order of
// the periods are in the functional requirements of Part 2, not in section
// 2.12, so this type does not check them.
//
// ChargingScheduleType holds a list (chargingSchedulePeriod), so == does
// not compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.12
// ChargingScheduleType.
type ChargingScheduleType struct {
	id                     Integer
	startSchedule          *DateTime
	duration               *Integer
	chargingRateUnit       ChargingRateUnitEnumType
	minChargingRate        *Decimal
	chargingSchedulePeriod []ChargingSchedulePeriodType
	salesTariff            *SalesTariffType
	customData             *CustomDataType
}

// NewChargingScheduleType creates a new [ChargingScheduleType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingRateUnit is a [ChargingRateUnitEnumType] value (sections
//     2.12 and 3.15): "Required". An empty value wraps [ErrEmptyValue];
//     any other value wraps [ErrInvalidValue].
//   - MinChargingRate, when set, has at most one fraction digit: "Accepts
//     at most one digit fraction (e.g. 8.1)". It wraps [ErrInvalidValue].
//   - ChargingSchedulePeriod has 1 to 1024 items (section 2.12,
//     cardinality 1..1024). An empty list wraps [ErrEmptyValue]; more than
//     1024 items wrap [ErrInvalidValue].
//   - SalesTariff, when set, meets the rules of [SalesTariffType]. The
//     Field of each error starts with "salesTariff.".
//
// The items of ChargingSchedulePeriod need no check: every
// [ChargingSchedulePeriodType] from [NewChargingSchedulePeriodType], and
// the zero value, is valid.
func NewChargingScheduleType(
	fields ChargingScheduleTypeFields,
) (ChargingScheduleType, error) {
	schedule := ChargingScheduleType{
		id:                     fields.Id,
		startSchedule:          copyPointer(fields.StartSchedule),
		duration:               copyPointer(fields.Duration),
		chargingRateUnit:       fields.ChargingRateUnit,
		minChargingRate:        copyPointer(fields.MinChargingRate),
		chargingSchedulePeriod: cloneList(fields.ChargingSchedulePeriod),
		salesTariff:            copyPointer(fields.SalesTariff),
		customData:             copyPointer(fields.CustomData),
	}

	err := schedule.validate()
	if err != nil {
		return ChargingScheduleType{}, err
	}

	return schedule, nil
}

// Id returns id (section 2.12).
func (c ChargingScheduleType) Id() Integer {
	return c.id
}

// StartSchedule returns a copy of startSchedule (section 2.12), or nil if
// the field is absent.
func (c ChargingScheduleType) StartSchedule() *DateTime {
	return copyPointer(c.startSchedule)
}

// Duration returns a copy of duration (section 2.12), in seconds, or nil
// if the field is absent.
func (c ChargingScheduleType) Duration() *Integer {
	return copyPointer(c.duration)
}

// ChargingRateUnit returns chargingRateUnit (section 2.12).
func (c ChargingScheduleType) ChargingRateUnit() ChargingRateUnitEnumType {
	return c.chargingRateUnit
}

// MinChargingRate returns a copy of minChargingRate (section 2.12), with at
// most one fraction digit, or nil if the field is absent.
func (c ChargingScheduleType) MinChargingRate() *Decimal {
	return copyPointer(c.minChargingRate)
}

// ChargingSchedulePeriod returns a copy of chargingSchedulePeriod (section
// 2.12). A change to the returned slice does not change the
// [ChargingScheduleType].
func (c ChargingScheduleType) ChargingSchedulePeriod() []ChargingSchedulePeriodType {
	return slices.Clone(c.chargingSchedulePeriod)
}

// SalesTariff returns a copy of salesTariff (section 2.12), or nil if the
// field is absent.
func (c ChargingScheduleType) SalesTariff() *SalesTariffType {
	return copyPointer(c.salesTariff)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingScheduleType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingScheduleType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name, and a list only by its length. For example:
//
//	ChargingScheduleType{id: 1, chargingRateUnit: A,
//	chargingSchedulePeriod: [2 items]}
//
// The format may change between releases; do not parse it.
func (c ChargingScheduleType) String() string {
	text := newClassText("ChargingScheduleType")
	text.add("id", c.id.String())
	addOptional(text, "startSchedule", c.startSchedule)
	addOptional(text, durationField, c.duration)
	text.add(chargingRateUnitField, c.chargingRateUnit.String())
	addOptional(text, minChargingRateField, c.minChargingRate)
	text.list(chargingSchedulePeriodField, len(c.chargingSchedulePeriod))
	addOptional(text, "salesTariff", c.salesTariff)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingScheduleType] meets the rules of
// section 2.12 and of its sales tariff. It returns nil for every value from
// [NewChargingScheduleType]. For the zero value ChargingScheduleType{}, it
// returns the *ValidationError of chargingRateUnit and of
// chargingSchedulePeriod, which wrap [ErrEmptyValue]. validate never
// panics.
func (c ChargingScheduleType) validate() error {
	var rateErr error
	if c.minChargingRate != nil {
		rateErr = inField(minChargingRateField, checkChargingRate(
			*c.minChargingRate,
			rateRule,
			chargingScheduleSection,
		))
	}

	return errors.Join(
		requiredChargingRateUnit(c.chargingRateUnit, chargingScheduleSection),
		rateErr,
		itemRange(
			chargingSchedulePeriodField,
			chargingSchedulePeriodType,
			schedulePeriodRule,
			chargingScheduleSection,
			len(c.chargingSchedulePeriod),
			maxScheduleItems,
		),
		optionalClass("salesTariff", c.salesTariff),
	)
}

// requiredChargingRateUnit checks chargingRateUnit, which sections 2.12
// and 2.18 require (see requiredEnum).
func requiredChargingRateUnit(
	unit ChargingRateUnitEnumType,
	section string,
) error {
	return requiredEnum(
		chargingRateUnitField,
		chargingRateUnitType,
		unit,
		chargingRateUnitRule,
		section,
		chargingRateUnitSection,
	)
}
