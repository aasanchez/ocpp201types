//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testLimit is a charging rate limit with one fraction digit.
	testLimit = "16.5"
	// testFineLimit is a charging rate limit with two fraction digits.
	testFineLimit = "16.25"
	// testDuration is a duration in seconds.
	testDuration = 3600
	// testPhase is a valid phaseToUse.
	testPhase = 2
	// testBadPhase is a phaseToUse out of range.
	testBadPhase = 4
	// testMultiplierOut is an amountMultiplier out of range.
	testMultiplierOut = 4
	// testTariffName is a sales tariff description.
	testTariffName = "Night tariff"
)

// periodFields returns the fields of a ChargingSchedulePeriodType with the
// limit testLimit and no optional field.
func periodFields(t *testing.T) ChargingSchedulePeriodTypeFields {
	t.Helper()

	return ChargingSchedulePeriodTypeFields{
		StartPeriod:  mustInteger(t, testZero),
		Limit:        must[Decimal](t)(NewDecimal(testLimit)),
		NumberPhases: nil,
		PhaseToUse:   nil,
		CustomData:   nil,
	}
}

// onePeriod returns a list with one valid ChargingSchedulePeriodType.
func onePeriod(t *testing.T) []ChargingSchedulePeriodType {
	t.Helper()

	return []ChargingSchedulePeriodType{must[ChargingSchedulePeriodType](t)(
		NewChargingSchedulePeriodType(periodFields(t)),
	)}
}

// scheduleFields returns the fields of a ChargingScheduleType with one
// period and no optional field.
func scheduleFields(t *testing.T) ChargingScheduleTypeFields {
	t.Helper()

	return ChargingScheduleTypeFields{
		Id:                     mustInteger(t, oneItem),
		StartSchedule:          nil,
		Duration:               nil,
		ChargingRateUnit:       ChargingRateUnitEnumTypeA,
		MinChargingRate:        nil,
		ChargingSchedulePeriod: onePeriod(t),
		SalesTariff:            nil,
		CustomData:             nil,
	}
}

// profileFields returns the fields of a ChargingProfileType with the
// purpose TxDefaultProfile, one schedule and no optional field.
func profileFields(t *testing.T) ChargingProfileTypeFields {
	t.Helper()

	return ChargingProfileTypeFields{
		Id:                     mustInteger(t, oneItem),
		StackLevel:             mustInteger(t, testZero),
		ChargingProfilePurpose: ChargingProfilePurposeEnumTypeTxDefaultProfile,
		ChargingProfileKind:    ChargingProfileKindEnumTypeAbsolute,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		TransactionId:          nil,
		ChargingSchedule: []ChargingScheduleType{
			must[ChargingScheduleType](t)(
				NewChargingScheduleType(scheduleFields(t)),
			),
		},
		CustomData: nil,
	}
}

// costOf returns a valid CostType.
func costOf(t *testing.T) CostType {
	t.Helper()

	return must[CostType](t)(NewCostType(CostTypeFields{
		CostKind:         CostKindEnumTypeCarbonDioxideEmission,
		Amount:           mustInteger(t, testMultiplier),
		AmountMultiplier: nil,
		CustomData:       nil,
	}))
}

// entryOf returns a valid SalesTariffEntryType with no optional field.
func entryOf(t *testing.T) SalesTariffEntryType {
	t.Helper()

	return must[SalesTariffEntryType](t)(NewSalesTariffEntryType(
		SalesTariffEntryTypeFields{
			EPriceLevel:          nil,
			RelativeTimeInterval: RelativeTimeIntervalType{},
			ConsumptionCost:      nil,
			CustomData:           nil,
		},
	))
}

func TestNewChargingSchedulePeriodType(t *testing.T) {
	t.Parallel()

	phases := mustInteger(t, oneItem)
	phase := mustInteger(t, testPhase)
	fields := periodFields(t)
	fields.NumberPhases = &phases
	fields.PhaseToUse = &phase

	period := must[ChargingSchedulePeriodType](t)(
		NewChargingSchedulePeriodType(fields),
	)
	if period.StartPeriod() != fields.StartPeriod ||
		period.Limit() != fields.Limit || *period.NumberPhases() != phases ||
		*period.PhaseToUse() != phase || period.CustomData() != nil {
		t.Errorf(errAccessorsFmt, period)
	}

	wantString(t, period.String(),
		"ChargingSchedulePeriodType{startPeriod: 0, limit: 16.5, "+
			"numberPhases: 1, phaseToUse: 2}")
}

func TestNewChargingSchedulePeriodType_Rules(t *testing.T) {
	t.Parallel()

	badPhase := mustInteger(t, testBadPhase)
	fields := periodFields(t)
	fields.Limit = must[Decimal](t)(NewDecimal(testFineLimit))
	fields.PhaseToUse = &badPhase

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		limitField, phaseToUseField, phaseToUseField)

	fields = periodFields(t)
	fields.Limit = must[Decimal](t)(NewDecimal(testFineLimit))
	_, err = NewChargingSchedulePeriodType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   limitField,
		Type:    decimalType,
		Value:   testFineLimit,
		Rule:    rateRule + ".",
		Section: chargingSchedulePeriodSection,
		Err:     ErrInvalidValue,
	})

	phase := mustInteger(t, testPhase)
	threePhases := mustInteger(t, testMultiplier)
	fields = periodFields(t)
	fields.NumberPhases = &threePhases
	fields.PhaseToUse = &phase
	_, err = NewChargingSchedulePeriodType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   phaseToUseField,
		Type:    integerType,
		Value:   "2",
		Rule:    phaseToUseRule,
		Section: chargingSchedulePeriodSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingScheduleType(t *testing.T) {
	t.Parallel()

	start := must[DateTime](t)(NewDateTime(testTimestamp))
	duration := mustInteger(t, testDuration)
	rate := must[Decimal](t)(NewDecimal(testLimit))
	tariff := must[SalesTariffType](t)(NewSalesTariffType(
		SalesTariffTypeFields{
			Id:                     mustInteger(t, oneItem),
			SalesTariffDescription: nil,
			NumEPriceLevels:        nil,
			SalesTariffEntry:       []SalesTariffEntryType{entryOf(t)},
			CustomData:             nil,
		},
	))
	fields := scheduleFields(t)
	fields.StartSchedule = &start
	fields.Duration = &duration
	fields.MinChargingRate = &rate
	fields.SalesTariff = &tariff

	schedule := must[ChargingScheduleType](t)(NewChargingScheduleType(fields))
	if schedule.Id() != fields.Id || *schedule.StartSchedule() != start ||
		*schedule.Duration() != duration ||
		schedule.ChargingRateUnit() != ChargingRateUnitEnumTypeA ||
		*schedule.MinChargingRate() != rate ||
		len(schedule.ChargingSchedulePeriod()) != oneItem ||
		schedule.SalesTariff() == nil || schedule.CustomData() != nil {
		t.Errorf(errAccessorsFmt, schedule)
	}

	wantString(t, schedule.String(),
		"ChargingScheduleType{id: 1, startSchedule: 2024-01-15T10:30:00Z, "+
			"duration: 3600, chargingRateUnit: A, minChargingRate: 16.5, "+
			"chargingSchedulePeriod: [1 item], salesTariff: "+
			"SalesTariffType{id: 1, salesTariffEntry: [1 item]}}")
}

func TestNewChargingScheduleType_Rules(t *testing.T) {
	t.Parallel()

	rate := must[Decimal](t)(NewDecimal(testFineLimit))
	tariff := SalesTariffType{}
	fields := scheduleFields(t)
	fields.ChargingRateUnit = ""
	fields.MinChargingRate = &rate
	fields.ChargingSchedulePeriod = nil
	fields.SalesTariff = &tariff

	_, err := NewChargingScheduleType(fields)

	requireFields(t, err, chargingRateUnitField, minChargingRateField,
		chargingSchedulePeriodField, "salesTariff."+salesTariffEntryField)

	found := ValidationErrors(err)

	if found[secondIndex].Rule != rateRule {
		t.Errorf("minChargingRate Rule = %q, want %q",
			found[secondIndex].Rule, rateRule)
	}

	fields = scheduleFields(t)
	fields.ChargingSchedulePeriod = make(
		[]ChargingSchedulePeriodType, maxScheduleItems+oneItem,
	)
	_, err = NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingSchedulePeriodField)
}

func TestNewCompositeScheduleType(t *testing.T) {
	t.Parallel()

	start := must[DateTime](t)(NewDateTime(testTimestamp))
	composite := must[CompositeScheduleType](t)(NewCompositeScheduleType(
		CompositeScheduleTypeFields{
			EvseId:                 mustInteger(t, testZero),
			Duration:               mustInteger(t, testDuration),
			ScheduleStart:          start,
			ChargingRateUnit:       ChargingRateUnitEnumTypeW,
			ChargingSchedulePeriod: onePeriod(t),
			CustomData:             nil,
		},
	))

	if composite.EvseId().Value() != testZero ||
		composite.Duration().Value() != testDuration ||
		composite.ScheduleStart() != start ||
		composite.ChargingRateUnit() != ChargingRateUnitEnumTypeW ||
		len(composite.ChargingSchedulePeriod()) != oneItem ||
		composite.CustomData() != nil {
		t.Errorf(errAccessorsFmt, composite)
	}

	wantString(t, composite.String(),
		"CompositeScheduleType{evseId: 0, duration: 3600, "+
			"scheduleStart: 2024-01-15T10:30:00Z, chargingRateUnit: W, "+
			"chargingSchedulePeriod: [1 item]}")

	_, err := NewCompositeScheduleType(CompositeScheduleTypeFields{
		EvseId:                 Integer{},
		Duration:               Integer{},
		ScheduleStart:          DateTime{},
		ChargingRateUnit:       testUnknownValue,
		ChargingSchedulePeriod: nil,
		CustomData:             nil,
	})
	requireFields(t, err, chargingRateUnitField, chargingSchedulePeriodField)
}

func TestNewChargingProfileType(t *testing.T) {
	t.Parallel()

	recurrency := RecurrencyKindEnumTypeDaily
	from := must[DateTime](t)(NewDateTime(testTimestamp))
	transaction := must[IdentifierString36](t)(
		NewIdentifierString36(testTransactionId),
	)
	fields := profileFields(t)
	fields.ChargingProfileKind = ChargingProfileKindEnumTypeRecurring
	fields.RecurrencyKind = &recurrency
	fields.ValidFrom = &from
	fields.ValidTo = &from
	fields.TransactionId = &transaction

	profile := must[ChargingProfileType](t)(NewChargingProfileType(fields))
	if profile.Id() != fields.Id || profile.StackLevel() != fields.StackLevel ||
		profile.ChargingProfilePurpose() != fields.ChargingProfilePurpose ||
		profile.ChargingProfileKind() != ChargingProfileKindEnumTypeRecurring ||
		*profile.RecurrencyKind() != recurrency ||
		*profile.TransactionId() != transaction ||
		profile.CustomData() != nil {
		t.Errorf(errAccessorsFmt, profile)
	}

	checkProfileTimes(t, profile, from)

	wantString(t, profile.String(),
		"ChargingProfileType{id: 1, stackLevel: 0, "+
			"chargingProfilePurpose: TxDefaultProfile, "+
			"chargingProfileKind: Recurring, recurrencyKind: Daily, "+
			"validFrom: 2024-01-15T10:30:00Z, "+
			"validTo: 2024-01-15T10:30:00Z, transactionId: TX-0001, "+
			"chargingSchedule: [1 item]}")
}

// checkProfileTimes fails the test unless validFrom and validTo of profile
// are from, and profile has one charging schedule.
func checkProfileTimes(
	t *testing.T,
	profile ChargingProfileType,
	from DateTime,
) {
	t.Helper()

	if *profile.ValidFrom() != from || *profile.ValidTo() != from ||
		len(profile.ChargingSchedule()) != oneItem {
		t.Errorf(errAccessorsFmt, profile)
	}
}

func TestNewChargingProfileType_TxProfileSchedules(t *testing.T) {
	t.Parallel()

	fields := profileFields(t)
	fields.ChargingProfilePurpose = ChargingProfilePurposeEnumTypeTxProfile
	fields.ChargingSchedule = append(fields.ChargingSchedule,
		fields.ChargingSchedule[firstIndex])

	profile := must[ChargingProfileType](t)(NewChargingProfileType(fields))
	if len(profile.ChargingSchedule()) != twoItems {
		t.Errorf(errAccessorsFmt, profile)
	}
}

func TestNewChargingProfileType_Rules(t *testing.T) {
	t.Parallel()

	recurrency := RecurrencyKindEnumType(testUnknownValue)
	fields := profileFields(t)
	fields.StackLevel = mustInteger(t, testNegative)
	fields.ChargingProfilePurpose = ""
	fields.ChargingProfileKind = testUnknownValue
	fields.RecurrencyKind = &recurrency
	fields.ChargingSchedule = []ChargingScheduleType{
		fields.ChargingSchedule[firstIndex],
		{},
	}

	_, err := NewChargingProfileType(fields)

	requireFields(t, err,
		stackLevelField,
		chargingProfilePurposeField,
		"chargingProfileKind",
		"recurrencyKind",
		chargingScheduleField,
		"chargingSchedule[1]."+chargingRateUnitField,
		"chargingSchedule[1]."+chargingSchedulePeriodField,
	)

	fields = profileFields(t)
	fields.ChargingSchedule = nil
	_, err = NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, chargingScheduleField)

	fields = profileFields(t)
	fields.ChargingProfilePurpose = ChargingProfilePurposeEnumTypeTxProfile
	schedule := fields.ChargingSchedule[firstIndex]
	fields.ChargingSchedule = []ChargingScheduleType{
		schedule, schedule, schedule, schedule,
	}
	_, err = NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingScheduleField)
}

func TestNewCostType(t *testing.T) {
	t.Parallel()

	multiplier := mustInteger(t, testNegative)
	cost := must[CostType](t)(NewCostType(CostTypeFields{
		CostKind:         CostKindEnumTypeRelativePricePercentage,
		Amount:           mustInteger(t, testMultiplier),
		AmountMultiplier: &multiplier,
		CustomData:       nil,
	}))

	if cost.CostKind() != CostKindEnumTypeRelativePricePercentage ||
		cost.Amount().Value() != testMultiplier ||
		*cost.AmountMultiplier() != multiplier || cost.CustomData() != nil {
		t.Errorf(errAccessorsFmt, cost)
	}

	wantString(t, cost.String(),
		"CostType{costKind: RelativePricePercentage, amount: 3, "+
			"amountMultiplier: -1}")

	outOfRange := mustInteger(t, testMultiplierOut)
	_, err := NewCostType(CostTypeFields{
		CostKind:         "",
		Amount:           Integer{},
		AmountMultiplier: &outOfRange,
		CustomData:       nil,
	})

	found := ValidationErrors(err)
	if len(found) != twoItems || found[firstIndex].Field != costKindField ||
		found[secondIndex].Field != amountMultiplierField ||
		found[secondIndex].Rule != amountMultiplierRule {
		t.Errorf("errors = %v", err)
	}
}

func TestNewConsumptionCostType(t *testing.T) {
	t.Parallel()

	start := must[Decimal](t)(NewDecimal(testLimit))
	costs := []CostType{costOf(t)}
	consumption := must[ConsumptionCostType](t)(NewConsumptionCostType(
		ConsumptionCostTypeFields{
			StartValue: start,
			Cost:       costs,
			CustomData: nil,
		},
	))

	costs[firstIndex] = CostType{}

	if consumption.StartValue() != start ||
		consumption.Cost()[firstIndex].CostKind() !=
			CostKindEnumTypeCarbonDioxideEmission ||
		consumption.CustomData() != nil {
		t.Errorf(errAccessorsFmt, consumption)
	}

	wantString(t, consumption.String(),
		"ConsumptionCostType{startValue: 16.5, cost: [1 item]}")

	_, err := NewConsumptionCostType(ConsumptionCostTypeFields{
		StartValue: Decimal{},
		Cost:       nil,
		CustomData: nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   costField,
		Type:    "CostType",
		Value:   "",
		Rule:    costRule,
		Section: consumptionCostSection,
		Err:     ErrEmptyValue,
	})

	_, err = NewConsumptionCostType(ConsumptionCostTypeFields{
		StartValue: Decimal{},
		Cost:       []CostType{{}, costOf(t), costOf(t), costOf(t)},
		CustomData: nil,
	})
	requireFields(t, err, costField, "cost[0].costKind")
}

func TestNewRelativeTimeIntervalType(t *testing.T) {
	t.Parallel()

	duration := mustInteger(t, testDuration)
	interval := NewRelativeTimeIntervalType(RelativeTimeIntervalTypeFields{
		Start:      mustInteger(t, testZero),
		Duration:   &duration,
		CustomData: nil,
	})

	if interval.Start().Value() != testZero ||
		*interval.Duration() != duration || interval.CustomData() != nil {
		t.Errorf(errAccessorsFmt, interval)
	}

	wantString(t, interval.String(),
		"RelativeTimeIntervalType{start: 0, duration: 3600}")
}

func TestNewSalesTariffEntryType(t *testing.T) {
	t.Parallel()

	level := mustInteger(t, oneItem)
	consumption := must[ConsumptionCostType](t)(NewConsumptionCostType(
		ConsumptionCostTypeFields{
			StartValue: Decimal{},
			Cost:       []CostType{costOf(t)},
			CustomData: nil,
		},
	))
	entry := must[SalesTariffEntryType](t)(NewSalesTariffEntryType(
		SalesTariffEntryTypeFields{
			EPriceLevel:          &level,
			RelativeTimeInterval: RelativeTimeIntervalType{},
			ConsumptionCost:      []ConsumptionCostType{consumption},
			CustomData:           nil,
		},
	))

	if *entry.EPriceLevel() != level ||
		entry.RelativeTimeInterval().Start().Value() != testZero ||
		len(entry.ConsumptionCost()) != oneItem || entry.CustomData() != nil {
		t.Errorf(errAccessorsFmt, entry)
	}

	wantString(t, entry.String(),
		"SalesTariffEntryType{ePriceLevel: 1, relativeTimeInterval: "+
			"RelativeTimeIntervalType{start: 0}, consumptionCost: [1 item]}")

	negative := mustInteger(t, testNegative)
	_, err := NewSalesTariffEntryType(SalesTariffEntryTypeFields{
		EPriceLevel:          &negative,
		RelativeTimeInterval: RelativeTimeIntervalType{},
		ConsumptionCost: []ConsumptionCostType{
			consumption, consumption, consumption, {},
		},
		CustomData: nil,
	})
	requireFields(t, err,
		ePriceLevelField, consumptionCostField, "consumptionCost[3].cost")
}

func TestNewSalesTariffType(t *testing.T) {
	t.Parallel()

	name := must[String32](t)(NewString32(testTariffName))
	levels := mustInteger(t, twoItems)
	entries := []SalesTariffEntryType{entryOf(t), entryOf(t)}
	tariff := must[SalesTariffType](t)(NewSalesTariffType(
		SalesTariffTypeFields{
			Id:                     mustInteger(t, oneItem),
			SalesTariffDescription: &name,
			NumEPriceLevels:        &levels,
			SalesTariffEntry:       entries,
			CustomData:             nil,
		},
	))

	if tariff.Id().Value() != oneItem ||
		*tariff.SalesTariffDescription() != name ||
		*tariff.NumEPriceLevels() != levels ||
		len(tariff.SalesTariffEntry()) != twoItems ||
		tariff.CustomData() != nil {
		t.Errorf(errAccessorsFmt, tariff)
	}

	wantString(t, tariff.String(),
		"SalesTariffType{id: 1, salesTariffDescription: Night tariff, "+
			"numEPriceLevels: 2, salesTariffEntry: [2 items]}")

	_, err := NewSalesTariffType(SalesTariffTypeFields{
		Id:                     Integer{},
		SalesTariffDescription: nil,
		NumEPriceLevels:        nil,
		SalesTariffEntry: make(
			[]SalesTariffEntryType, maxScheduleItems+oneItem,
		),
		CustomData: nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue, salesTariffEntryField)
}

// requireFields fails the test unless err holds one *ValidationError for
// each field of fields, in order.
func requireFields(t *testing.T, err error, fields ...string) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != len(fields) {
		t.Fatalf("%d errors, want %d: %v", len(found), len(fields), err)
	}

	for index, field := range fields {
		if found[index].Field != field {
			t.Errorf("error %d: Field = %q, want %q",
				index, found[index].Field, field)
		}
	}
}
