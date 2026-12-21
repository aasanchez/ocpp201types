//go:build !functional && !integration

package ocpp201types_test

import (
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

// The class fuzzers build each field with its own constructor, as a
// transport library does, and then call the class constructor. They check
// that the constructor accepts the fields exactly when the rules of its
// section hold. On an error the constructor must return the zero value and
// only *ValidationError values that wrap ErrInvalidValue or ErrEmptyValue.

const (
	// maxRateFraction is the number of fraction digits that limit accepts
	// (Part 2, Datatypes, section 2.11: "Accepts at most one digit
	// fraction").
	maxRateFraction = 1
	// minPhaseToUse and maxPhaseToUse bound phaseToUse (section 2.11:
	// "Values: 1..3").
	minPhaseToUse = 1
	maxPhaseToUse = 3
	// singlePhase is the only numberPhases that allows phaseToUse
	// (section 2.11: "Used if numberPhases=1").
	singlePhase = 1
	// minSeverity and maxSeverity bound severity (section 2.52: "The
	// severity range is 0-9").
	minSeverity = 0
	maxSeverity = 9
	// minPercent and maxPercent bound stateOfCharge, fullSoC and bulkSoC
	// (section 2.21: "0 <= val <= 100").
	minPercent = 0
	maxPercent = 100
	// Seeds of the class fuzzers.
	seedThree       = 3
	seedNine        = 9
	seedTen         = 10
	seedHundred     = 100
	seedOverHundred = 101
	seedEvCurrent   = 32
	seedEvVoltage   = 400
	seedRateOne     = "8.1"
	seedRateTwo     = "8.15"
	seedRateWhole   = "16"
	seedMonitorUp   = "UpperThreshold"
	seedMonitorBad  = "Bogus"
)

// buildInteger builds an Integer with NewInteger and skips the input when
// the value is outside the 32-bit range: that case is FuzzInteger's.
func buildInteger(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip("integer out of range")
	}

	return integer
}

// buildDecimal builds a Decimal with NewDecimal and skips the input when
// it is not decimal notation: that case is FuzzDecimal's.
func buildDecimal(t *testing.T, text string) types.Decimal {
	t.Helper()
	skipLarge(t, text)

	decimal, err := types.NewDecimal(text)
	if err != nil {
		t.Skip("not decimal notation")
	}

	return decimal
}

// optionalInteger returns a pointer to an Integer built from value when
// present is true, and nil otherwise.
//
//nolint:revive // The fuzzer chooses whether the field is present.
func optionalInteger(t *testing.T, value int, present bool) *types.Integer {
	t.Helper()

	if !present {
		return nil
	}

	return new(buildInteger(t, value))
}

// checkAccepted fails t when the constructor accepted fields that break a
// rule, or rejected fields that meet every rule. valid reports whether the
// fields meet every rule.
func checkAccepted[T any](t *testing.T, value T, err error, valid func() bool) {
	t.Helper()

	if accepted(t, value, err) != valid() {
		t.Fatalf("valid = %t, but error = %v", valid(), err)
	}
}

// inRange reports whether integer is absent or within lower and upper.
func inRange(integer *types.Integer, lower, upper int32) bool {
	return integer == nil ||
		(integer.Value() >= lower && integer.Value() <= upper)
}

func FuzzChargingSchedulePeriodType(f *testing.F) {
	f.Add(seedRateOne, seedThree, true, seedOne, false)
	f.Add(seedRateWhole, seedOne, true, seedThree, true)
	f.Add(seedRateTwo, seedOne, true, seedOne, true)
	f.Add(seedRateOne, seedThree, true, seedOne, true)
	f.Add(seedRateOne, seedZero, false, seedZero, true)

	f.Fuzz(func(
		t *testing.T,
		limitText string,
		phases int,
		hasPhases bool,
		phaseToUse int,
		hasPhaseToUse bool,
	) {
		fields := types.ChargingSchedulePeriodTypeFields{
			StartPeriod:  buildInteger(t, seedZero),
			Limit:        buildDecimal(t, limitText),
			NumberPhases: optionalInteger(t, phases, hasPhases),
			PhaseToUse:   optionalInteger(t, phaseToUse, hasPhaseToUse),
			CustomData:   nil,
		}

		period, err := types.NewChargingSchedulePeriodType(fields)
		checkAccepted(t, period, err, func() bool {
			return validPeriod(fields)
		})
	})
}

// validPeriod reports whether fields meet the rules of section 2.11.
func validPeriod(fields types.ChargingSchedulePeriodTypeFields) bool {
	if fields.Limit.FractionDigits() > maxRateFraction {
		return false
	}

	if fields.PhaseToUse == nil {
		return true
	}

	return inRange(fields.PhaseToUse, minPhaseToUse, maxPhaseToUse) &&
		fields.NumberPhases != nil &&
		fields.NumberPhases.Value() == singlePhase
}

func FuzzVariableMonitoringType(f *testing.F) {
	f.Add(seedMonitorUp, seedZero)
	f.Add(seedMonitorUp, seedNine)
	f.Add(seedMonitorUp, seedTen)
	f.Add(seedMonitorUp, seedMinusOne)
	f.Add(seedMonitorBad, seedOne)
	f.Add("", seedOne)

	f.Fuzz(func(t *testing.T, monitorType string, severity int) {
		skipLarge(t, monitorType)

		fields := types.VariableMonitoringTypeFields{
			Id:          buildInteger(t, seedOne),
			Transaction: false,
			Value:       buildDecimal(t, seedRateWhole),
			Type:        types.MonitorEnumType(monitorType),
			Severity:    buildInteger(t, severity),
			CustomData:  nil,
		}

		monitoring, err := types.NewVariableMonitoringType(fields)
		checkAccepted(t, monitoring, err, func() bool {
			return fields.Type.IsValid() &&
				inRange(&fields.Severity, minSeverity, maxSeverity)
		})
	})
}

func FuzzDCChargingParametersType(f *testing.F) {
	f.Add(seedZero, true, seedHundred, true, seedNine, false)
	f.Add(seedOverHundred, true, seedZero, false, seedZero, false)
	f.Add(seedMinusOne, false, seedMinusOne, true, seedHundred, true)

	f.Fuzz(func(
		t *testing.T,
		stateOfCharge int,
		hasStateOfCharge bool,
		fullSoC int,
		hasFullSoC bool,
		bulkSoC int,
		hasBulkSoC bool,
	) {
		fields := types.DCChargingParametersTypeFields{
			EvMaxCurrent: buildInteger(t, seedEvCurrent),
			EvMaxVoltage: buildInteger(t, seedEvVoltage),
			EnergyAmount: nil,
			EvMaxPower:   nil,
			StateOfCharge: optionalInteger(
				t,
				stateOfCharge,
				hasStateOfCharge,
			),
			EvEnergyCapacity: nil,
			FullSoC:          optionalInteger(t, fullSoC, hasFullSoC),
			BulkSoC:          optionalInteger(t, bulkSoC, hasBulkSoC),
			CustomData:       nil,
		}

		parameters, err := types.NewDCChargingParametersType(fields)
		checkAccepted(t, parameters, err, func() bool {
			return inRange(fields.StateOfCharge, minPercent, maxPercent) &&
				inRange(fields.FullSoC, minPercent, maxPercent) &&
				inRange(fields.BulkSoC, minPercent, maxPercent)
		})
	})
}
