//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testEnergyAmount is an amount of energy in Wh.
	testEnergyAmount = 20000
	// testMinCurrent and testMaxCurrent are currents in amps.
	testMinCurrent = 6
	testMaxCurrent = 32
	// testMaxVoltage is a voltage.
	testMaxVoltage = 400
	// testPercent is a valid percent.
	testPercent = 40
	// testOverPercent is one more than the largest percent.
	testOverPercent = 101
)

func TestNewACChargingParametersType(t *testing.T) {
	t.Parallel()

	energy := mustInteger(t, testEnergyAmount)
	minCurrent := mustInteger(t, testMinCurrent)
	maxCurrent := mustInteger(t, testMaxCurrent)
	voltage := mustInteger(t, testMaxVoltage)
	params := NewACChargingParametersType(ACChargingParametersTypeFields{
		EnergyAmount: energy,
		EvMinCurrent: minCurrent,
		EvMaxCurrent: maxCurrent,
		EvMaxVoltage: voltage,
		CustomData:   nil,
	})

	if params.EnergyAmount() != energy || params.EvMinCurrent() != minCurrent ||
		params.EvMaxCurrent() != maxCurrent ||
		params.EvMaxVoltage() != voltage || params.CustomData() != nil {
		t.Errorf(errAccessorsFmt, params)
	}

	wantString(t, params.String(),
		"ACChargingParametersType{energyAmount: 20000, evMinCurrent: 6, "+
			"evMaxCurrent: 32, evMaxVoltage: 400}")
}

// dcFields returns the fields of a DCChargingParametersType with no
// optional field.
func dcFields(t *testing.T) DCChargingParametersTypeFields {
	t.Helper()

	return DCChargingParametersTypeFields{
		EvMaxCurrent:     mustInteger(t, testMaxCurrent),
		EvMaxVoltage:     mustInteger(t, testMaxVoltage),
		EnergyAmount:     nil,
		EvMaxPower:       nil,
		StateOfCharge:    nil,
		EvEnergyCapacity: nil,
		FullSoC:          nil,
		BulkSoC:          nil,
		CustomData:       nil,
	}
}

func TestNewDCChargingParametersType(t *testing.T) {
	t.Parallel()

	energy := mustInteger(t, testEnergyAmount)
	power := mustInteger(t, testEnergyAmount)
	soc := mustInteger(t, testPercent)
	capacity := mustInteger(t, testEnergyAmount)
	full := mustInteger(t, maxPercent)
	bulk := mustInteger(t, minPercent)
	fields := dcFields(t)
	fields.EnergyAmount = &energy
	fields.EvMaxPower = &power
	fields.StateOfCharge = &soc
	fields.EvEnergyCapacity = &capacity
	fields.FullSoC = &full
	fields.BulkSoC = &bulk

	params := must[DCChargingParametersType](t)(
		NewDCChargingParametersType(fields),
	)
	if params.EvMaxCurrent() != fields.EvMaxCurrent ||
		params.EvMaxVoltage() != fields.EvMaxVoltage ||
		*params.EnergyAmount() != energy || *params.EvMaxPower() != power ||
		*params.StateOfCharge() != soc ||
		*params.EvEnergyCapacity() != capacity ||
		*params.FullSoC() != full || *params.BulkSoC() != bulk ||
		params.CustomData() != nil {
		t.Errorf(errAccessorsFmt, params)
	}

	wantString(t, params.String(),
		"DCChargingParametersType{evMaxCurrent: 32, evMaxVoltage: 400, "+
			"energyAmount: 20000, evMaxPower: 20000, stateOfCharge: 40, "+
			"evEnergyCapacity: 20000, fullSoC: 100, bulkSoC: 0}")
}

func TestNewDCChargingParametersType_Percent(t *testing.T) {
	t.Parallel()

	over := mustInteger(t, testOverPercent)
	negative := mustInteger(t, testNegative)
	fields := dcFields(t)
	fields.StateOfCharge = &over
	fields.FullSoC = &negative
	fields.BulkSoC = &over

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		stateOfChargeField, fullSoCField, bulkSoCField)

	fields = dcFields(t)
	fields.StateOfCharge = &over
	_, err = NewDCChargingParametersType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   stateOfChargeField,
		Type:    percentType,
		Value:   "101",
		Rule:    "0 <= val <= 100",
		Section: dcChargingParametersSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingLimitType(t *testing.T) {
	t.Parallel()

	critical := true
	limit := must[ChargingLimitType](t)(NewChargingLimitType(
		ChargingLimitTypeFields{
			ChargingLimitSource: ChargingLimitSourceEnumTypeEMS,
			IsGridCritical:      &critical,
			CustomData:          nil,
		},
	))

	if limit.ChargingLimitSource() != ChargingLimitSourceEnumTypeEMS ||
		!*limit.IsGridCritical() || limit.CustomData() != nil {
		t.Errorf(errAccessorsFmt, limit)
	}

	wantString(t, limit.String(),
		"ChargingLimitType{chargingLimitSource: EMS, isGridCritical: true}")

	_, err := NewChargingLimitType(ChargingLimitTypeFields{
		ChargingLimitSource: "",
		IsGridCritical:      nil,
		CustomData:          nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, chargingLimitSourceField)

	_, err = NewChargingLimitType(ChargingLimitTypeFields{
		ChargingLimitSource: testUnknownValue,
		IsGridCritical:      nil,
		CustomData:          nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue, chargingLimitSourceField)
}

func TestNewChargingNeedsType(t *testing.T) {
	t.Parallel()

	departure := must[DateTime](t)(NewDateTime(testTimestamp))
	acParams := NewACChargingParametersType(ACChargingParametersTypeFields{
		EnergyAmount: Integer{},
		EvMinCurrent: Integer{},
		EvMaxCurrent: Integer{},
		EvMaxVoltage: Integer{},
		CustomData:   nil,
	})
	dcParams := must[DCChargingParametersType](t)(
		NewDCChargingParametersType(dcFields(t)),
	)
	needs := must[ChargingNeedsType](t)(NewChargingNeedsType(
		ChargingNeedsTypeFields{
			RequestedEnergyTransfer: EnergyTransferModeEnumTypeDC,
			DepartureTime:           &departure,
			AcChargingParameters:    &acParams,
			DcChargingParameters:    &dcParams,
			CustomData:              nil,
		},
	))

	if needs.RequestedEnergyTransfer() != EnergyTransferModeEnumTypeDC ||
		*needs.DepartureTime() != departure ||
		needs.AcChargingParameters() == nil ||
		needs.DcChargingParameters() == nil || needs.CustomData() != nil {
		t.Errorf(errAccessorsFmt, needs)
	}

	wantString(t, needs.String(),
		"ChargingNeedsType{requestedEnergyTransfer: DC, "+
			"departureTime: 2024-01-15T10:30:00Z, acChargingParameters: "+
			"ACChargingParametersType{energyAmount: 0, evMinCurrent: 0, "+
			"evMaxCurrent: 0, evMaxVoltage: 0}, dcChargingParameters: "+
			"DCChargingParametersType{evMaxCurrent: 32, evMaxVoltage: 400}}")

	_, err := NewChargingNeedsType(ChargingNeedsTypeFields{
		RequestedEnergyTransfer: "",
		DepartureTime:           nil,
		AcChargingParameters:    nil,
		DcChargingParameters:    nil,
		CustomData:              nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   requestedEnergyTransferField,
		Type:    "EnergyTransferModeEnumType",
		Value:   "",
		Rule:    "Required. Mode of energy transfer requested by the EV.",
		Section: "Datatypes 2.8",
		Err:     ErrEmptyValue,
	})
}

func TestNewChargingProfileCriterionType(t *testing.T) {
	t.Parallel()

	purpose := ChargingProfilePurposeEnumTypeTxProfile
	level := mustInteger(t, minStackLevel)
	ids := []Integer{mustInteger(t, oneItem)}
	sources := []ChargingLimitSourceEnumType{
		ChargingLimitSourceEnumTypeEMS, ChargingLimitSourceEnumTypeSO,
	}
	criterion := must[ChargingProfileCriterionType](t)(
		NewChargingProfileCriterionType(ChargingProfileCriterionTypeFields{
			ChargingProfilePurpose: &purpose,
			StackLevel:             &level,
			ChargingProfileId:      ids,
			ChargingLimitSource:    sources,
			CustomData:             nil,
		}),
	)

	sources[firstIndex] = ChargingLimitSourceEnumTypeCSO
	returned := criterion.ChargingLimitSource()
	returned[secondIndex] = ChargingLimitSourceEnumTypeCSO

	if *criterion.ChargingProfilePurpose() != purpose ||
		*criterion.StackLevel() != level ||
		len(criterion.ChargingProfileId()) != oneItem ||
		criterion.ChargingLimitSource()[firstIndex] !=
			ChargingLimitSourceEnumTypeEMS ||
		criterion.ChargingLimitSource()[secondIndex] !=
			ChargingLimitSourceEnumTypeSO ||
		criterion.CustomData() != nil {
		t.Errorf(errAccessorsFmt, criterion)
	}

	wantString(t, criterion.String(),
		"ChargingProfileCriterionType{chargingProfilePurpose: TxProfile, "+
			"stackLevel: 0, chargingProfileId: [1 item], "+
			"chargingLimitSource: [2 items]}")

	empty := must[ChargingProfileCriterionType](t)(
		NewChargingProfileCriterionType(ChargingProfileCriterionTypeFields{
			ChargingProfilePurpose: nil,
			StackLevel:             nil,
			ChargingProfileId:      []Integer{},
			ChargingLimitSource:    []ChargingLimitSourceEnumType{},
			CustomData:             nil,
		}),
	)
	if empty.ChargingProfileId() != nil || empty.ChargingLimitSource() != nil {
		t.Errorf(errAccessorsFmt, empty)
	}

	wantString(t, empty.String(), "ChargingProfileCriterionType{}")
}

func TestNewChargingProfileCriterionType_Rules(t *testing.T) {
	t.Parallel()

	purpose := ChargingProfilePurposeEnumType(testUnknownValue)
	level := mustInteger(t, testNegative)
	sources := []ChargingLimitSourceEnumType{
		ChargingLimitSourceEnumTypeEMS,
		"",
		testUnknownValue,
		ChargingLimitSourceEnumTypeSO,
		ChargingLimitSourceEnumTypeCSO,
	}

	_, err := NewChargingProfileCriterionType(
		ChargingProfileCriterionTypeFields{
			ChargingProfilePurpose: &purpose,
			StackLevel:             &level,
			ChargingProfileId:      nil,
			ChargingLimitSource:    sources,
			CustomData:             nil,
		},
	)

	found := ValidationErrors(err)
	wantFields := []string{
		chargingProfilePurposeField,
		stackLevelField,
		chargingLimitSourceField,
		"chargingLimitSource[1]",
		"chargingLimitSource[2]",
	}

	if len(found) != len(wantFields) {
		t.Fatalf("%d errors, want %d: %v", len(found), len(wantFields), err)
	}

	for index, field := range wantFields {
		if found[index].Field != field {
			t.Errorf("error %d: Field = %q, want %q",
				index, found[index].Field, field)
		}
	}

	wantStack := ValidationError{
		Field:   stackLevelField,
		Type:    integerType,
		Value:   "-1",
		Rule:    stackLevelRule,
		Section: chargingProfileCriterionSection,
		Err:     ErrInvalidValue,
	}
	if *found[secondIndex] != wantStack {
		t.Errorf("stackLevel error = %+v, want %+v",
			*found[secondIndex], wantStack)
	}

	if found[twoItems].Value != itemCount(len(sources)) {
		t.Errorf("chargingLimitSource Value = %q, want %q",
			found[twoItems].Value, itemCount(len(sources)))
	}
}

func TestNewClearChargingProfileType(t *testing.T) {
	t.Parallel()

	evse := mustInteger(t, testZero)
	purpose := ChargingProfilePurposeEnumTypeTxDefaultProfile
	level := mustInteger(t, testNegative)
	cleared := must[ClearChargingProfileType](t)(NewClearChargingProfileType(
		ClearChargingProfileTypeFields{
			EvseId:                 &evse,
			ChargingProfilePurpose: &purpose,
			StackLevel:             &level,
			CustomData:             nil,
		},
	))

	if *cleared.EvseId() != evse ||
		*cleared.ChargingProfilePurpose() != purpose ||
		*cleared.StackLevel() != level || cleared.CustomData() != nil {
		t.Errorf(errAccessorsFmt, cleared)
	}

	wantString(t, cleared.String(),
		"ClearChargingProfileType{evseId: 0, "+
			"chargingProfilePurpose: TxDefaultProfile, stackLevel: -1}")

	badPurpose := ChargingProfilePurposeEnumType("")
	_, err := NewClearChargingProfileType(ClearChargingProfileTypeFields{
		EvseId:                 nil,
		ChargingProfilePurpose: &badPurpose,
		StackLevel:             nil,
		CustomData:             nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, chargingProfilePurposeField)
}
