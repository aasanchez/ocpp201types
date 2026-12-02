package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedulePeriodType)(nil)

const (
	// chargingSchedulePeriodSection is the section of Part 2 that defines
	// ChargingSchedulePeriodType.
	chargingSchedulePeriodSection = "Datatypes 2.11"
	// limitField is the spec name of the field limit.
	limitField = "limit"
	// phaseToUseField is the spec name of the field phaseToUse.
	phaseToUseField = "phaseToUse"
	// phaseToUseRule is the description of phaseToUse in section 2.11. It
	// states the range 1 to 3 and that phaseToUse is only allowed when
	// numberPhases is 1.
	phaseToUseRule = "Optional. Values: 1..3, Used if numberPhases=1 and if " +
		"the EVSE is capable of switching the phase connected to the EV, " +
		"i.e. ACPhaseSwitchingSupported is defined and true. It’s not " +
		"allowed unless both conditions above are true. If both conditions " +
		"are true, and phaseToUse is omitted, the Charging Station / EVSE " +
		"will make the selection on its own."
	// minPhaseToUse and maxPhaseToUse are the range of phaseToUse.
	minPhaseToUse = 1
	maxPhaseToUse = 3
	// singlePhase is the numberPhases that phaseToUse needs.
	singlePhase = 1
	// rateRule is the sentence of limit (section 2.11) and minChargingRate
	// (section 2.12) on fraction digits, without its final period.
	rateRule = "Accepts at most one digit fraction (e.g. 8.1)"
	// maxRateFractionDigits is the largest number of fraction digits that
	// rateRule allows.
	maxRateFractionDigits = 1
)

// ChargingSchedulePeriodTypeFields holds the validated fields of a
// [ChargingSchedulePeriodType] (section 2.11). Build each field with its
// own constructor; [NewChargingSchedulePeriodType] checks them.
type ChargingSchedulePeriodTypeFields struct {
	// StartPeriod is startPeriod, integer, 1..1. Spec: "Required. Start of
	// the period, in seconds from the start of schedule. The value of
	// StartPeriod also defines the stop time of the previous period."
	StartPeriod Integer
	// Limit is limit, decimal, 1..1. Spec: "Required. Charging rate limit
	// during the schedule period, in the applicable chargingRateUnit, for
	// example in Amperes (A) or Watts (W). Accepts at most one digit
	// fraction (e.g. 8.1)." Build it with [NewDecimal], which keeps every
	// digit, so the rule is checked on the exact value.
	Limit Decimal
	// NumberPhases is numberPhases, integer, 0..1. Spec: "Optional. The
	// number of phases that can be used for charging. For a DC EVSE this
	// field should be omitted. For an AC EVSE a default value of
	// numberPhases = 3 will be assumed if the field is absent." Set it to
	// nil to leave the field absent.
	NumberPhases *Integer
	// PhaseToUse is phaseToUse, integer, 0..1. Spec: "Optional. Values:
	// 1..3, Used if numberPhases=1 and if the EVSE is capable of switching
	// the phase connected to the EV, i.e. ACPhaseSwitchingSupported is
	// defined and true. It’s not allowed unless both conditions above are
	// true. If both conditions are true, and phaseToUse is omitted, the
	// Charging Station / EVSE will make the selection on its own." Set it
	// to nil to leave the field absent.
	PhaseToUse *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingSchedulePeriodType is the OCPP 2.0.1 class
// ChargingSchedulePeriodType: "Charging schedule period structure defines a
// time period in a charging schedule." It is used by [ChargingScheduleType]
// and [CompositeScheduleType].
//
// Fields: startPeriod (integer, 1..1), limit (decimal, 1..1), numberPhases
// (integer, 0..1), phaseToUse (integer, 0..1) and customData
// ([CustomDataType], 0..1).
//
// Not checked, because a type cannot know it: whether the EVSE supports
// phase switching (ACPhaseSwitchingSupported), and whether the EVSE is AC
// or DC. Section 2.11 states no range for startPeriod, limit or
// numberPhases. The advice "For a DC EVSE this field should be omitted" is
// not checked.
//
// Do not compare two ChargingSchedulePeriodType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.11
// ChargingSchedulePeriodType.
type ChargingSchedulePeriodType struct {
	startPeriod  Integer
	limit        Decimal
	numberPhases *Integer
	phaseToUse   *Integer
	customData   *CustomDataType
}

// NewChargingSchedulePeriodType creates a new [ChargingSchedulePeriodType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]:
//   - Limit has at most one fraction digit (section 2.11): "Accepts at
//     most one digit fraction (e.g. 8.1)."
//   - PhaseToUse, when set, is 1 to 3: "Values: 1..3".
//   - PhaseToUse, when set, comes with NumberPhases set to 1: "Used if
//     numberPhases=1 [...] It’s not allowed unless both conditions above
//     are true."
func NewChargingSchedulePeriodType(
	fields ChargingSchedulePeriodTypeFields,
) (ChargingSchedulePeriodType, error) {
	err := errors.Join(
		inField(limitField, checkChargingRate(
			fields.Limit,
			rateRule+".",
			chargingSchedulePeriodSection,
		)),
		integerRange(
			phaseToUseField,
			integerType,
			phaseToUseRule,
			chargingSchedulePeriodSection,
			fields.PhaseToUse,
			minPhaseToUse,
			maxPhaseToUse,
		),
		checkPhaseToUse(fields.PhaseToUse, fields.NumberPhases),
	)
	if err != nil {
		return ChargingSchedulePeriodType{}, err
	}

	return ChargingSchedulePeriodType{
		startPeriod:  fields.StartPeriod,
		limit:        fields.Limit,
		numberPhases: copyPointer(fields.NumberPhases),
		phaseToUse:   copyPointer(fields.PhaseToUse),
		customData:   copyPointer(fields.CustomData),
	}, nil
}

// StartPeriod returns startPeriod (section 2.11), in seconds from the
// start of the schedule.
func (c ChargingSchedulePeriodType) StartPeriod() Integer {
	return c.startPeriod
}

// Limit returns limit (section 2.11), in the chargingRateUnit of the
// schedule. It has at most one fraction digit.
func (c ChargingSchedulePeriodType) Limit() Decimal {
	return c.limit
}

// NumberPhases returns a copy of numberPhases (section 2.11), or nil if
// the field is absent.
func (c ChargingSchedulePeriodType) NumberPhases() *Integer {
	return copyPointer(c.numberPhases)
}

// PhaseToUse returns a copy of phaseToUse (section 2.11), 1 to 3, or nil
// if the field is absent.
func (c ChargingSchedulePeriodType) PhaseToUse() *Integer {
	return copyPointer(c.phaseToUse)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingSchedulePeriodType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingSchedulePeriodType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	ChargingSchedulePeriodType{startPeriod: 0, limit: 16.5, numberPhases: 1,
//	phaseToUse: 2}
//
// The format may change between releases; do not parse it.
func (c ChargingSchedulePeriodType) String() string {
	text := newClassText("ChargingSchedulePeriodType")
	text.add("startPeriod", c.startPeriod.String())
	text.add(limitField, c.limit.String())
	addOptional(text, "numberPhases", c.numberPhases)
	addOptional(text, phaseToUseField, c.phaseToUse)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// checkPhaseToUse checks that phaseToUse, when set, comes with
// numberPhases set to 1 (section 2.11). It returns a [*ValidationError]
// for phaseToUse that wraps [ErrInvalidValue] otherwise.
func checkPhaseToUse(phaseToUse, numberPhases *Integer) error {
	if phaseToUse == nil ||
		(numberPhases != nil && numberPhases.Value() == singlePhase) {
		return nil
	}

	return invalidValue(
		phaseToUseField,
		integerType,
		phaseToUse.String(),
		phaseToUseRule,
		chargingSchedulePeriodSection,
	)
}

// checkChargingRate checks a charging rate, the value of limit (section
// 2.11) or minChargingRate (section 2.12). It returns a [*ValidationError]
// that wraps [ErrInvalidValue] if rate has more than one fraction digit.
// rule is the spec sentence of the field: section 2.11 ends it with a
// period, section 2.12 does not.
func checkChargingRate(rate Decimal, rule, section string) error {
	if rate.FractionDigits() <= maxRateFractionDigits {
		return nil
	}

	return invalidValue("", decimalType, rate.String(), rule, section)
}
