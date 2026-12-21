//go:build !functional && !integration

package ocpp201types_test

import (
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

// Benchmarks of the class constructors and accessors. Each one builds its
// fields once, outside the timed loop, with the field constructors.

const (
	benchPeriodCount  = 24
	benchSampledCount = 50
	// benchPeriodStep is the startPeriod step between two periods, in
	// seconds.
	benchPeriodStep = 600
	// benchDuration is a schedule duration of one day, in seconds.
	benchDuration = 86400
	// benchId is the id of the profile and of the schedule.
	benchId = 1
	// benchZero is the stackLevel.
	benchZero = 0
	// benchSinglePhase is the numberPhases that allows phaseToUse.
	benchSinglePhase = 1
	// benchInvalidStackLevel is a stackLevel below the minimum of 0.
	benchInvalidStackLevel = -1
	// benchLimit is the limit of every period.
	benchLimit = "16.5"
	// benchSampledValue is the value of every sampled value.
	benchSampledValue = "1234.5"
	// benchTransactionId is the transactionId of the profile.
	benchTransactionId = "TX-0001"
)

func mustInteger(b *testing.B, value int) types.Integer {
	b.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		b.Fatal(err)
	}

	return integer
}

func mustDecimal(b *testing.B, text string) types.Decimal {
	b.Helper()

	decimal, err := types.NewDecimal(text)
	if err != nil {
		b.Fatal(err)
	}

	return decimal
}

func mustDateTime(b *testing.B) types.DateTime {
	b.Helper()

	dateTime, err := types.NewDateTime(sampleTimestamp)
	if err != nil {
		b.Fatal(err)
	}

	return dateTime
}

func mustIdentifier(b *testing.B, text string) types.IdentifierString36 {
	b.Helper()

	identifier, err := types.NewIdentifierString36(text)
	if err != nil {
		b.Fatal(err)
	}

	return identifier
}

// periods returns count charging schedule periods, benchPeriodStep apart.
func periods(b *testing.B, count int) []types.ChargingSchedulePeriodType {
	b.Helper()

	list := make([]types.ChargingSchedulePeriodType, count)

	for index := range list {
		period, err := types.NewChargingSchedulePeriodType(
			types.ChargingSchedulePeriodTypeFields{
				StartPeriod:  mustInteger(b, index*benchPeriodStep),
				Limit:        mustDecimal(b, benchLimit),
				NumberPhases: new(mustInteger(b, benchSinglePhase)),
				PhaseToUse:   new(mustInteger(b, benchSinglePhase)),
				CustomData:   nil,
			},
		)
		if err != nil {
			b.Fatal(err)
		}

		list[index] = period
	}

	return list
}

// scheduleFields returns the fields of a one-day schedule.
func scheduleFields(b *testing.B) types.ChargingScheduleTypeFields {
	b.Helper()

	return types.ChargingScheduleTypeFields{
		Id:                     mustInteger(b, benchId),
		StartSchedule:          new(mustDateTime(b)),
		Duration:               new(mustInteger(b, benchDuration)),
		ChargingRateUnit:       types.ChargingRateUnitEnumTypeA,
		MinChargingRate:        new(mustDecimal(b, benchLimit)),
		ChargingSchedulePeriod: periods(b, benchPeriodCount),
		SalesTariff:            nil,
		CustomData:             nil,
	}
}

// profileFields returns the fields of a TxProfile with one schedule.
func profileFields(b *testing.B) types.ChargingProfileTypeFields {
	b.Helper()

	schedule, err := types.NewChargingScheduleType(scheduleFields(b))
	if err != nil {
		b.Fatal(err)
	}

	transactionId, err := types.NewIdentifierString36(benchTransactionId)
	if err != nil {
		b.Fatal(err)
	}

	return types.ChargingProfileTypeFields{
		Id:                     mustInteger(b, benchId),
		StackLevel:             mustInteger(b, benchZero),
		ChargingProfilePurpose: types.ChargingProfilePurposeEnumTypeTxProfile,
		ChargingProfileKind:    types.ChargingProfileKindEnumTypeAbsolute,
		RecurrencyKind:         nil,
		ValidFrom:              new(mustDateTime(b)),
		ValidTo:                nil,
		TransactionId:          &transactionId,
		ChargingSchedule:       []types.ChargingScheduleType{schedule},
		CustomData:             nil,
	}
}

func BenchmarkNewChargingSchedulePeriodType(b *testing.B) {
	b.ReportAllocs()

	fields := types.ChargingSchedulePeriodTypeFields{
		StartPeriod:  mustInteger(b, benchZero),
		Limit:        mustDecimal(b, benchLimit),
		NumberPhases: new(mustInteger(b, benchSinglePhase)),
		PhaseToUse:   new(mustInteger(b, benchSinglePhase)),
		CustomData:   nil,
	}

	for b.Loop() {
		_, err := types.NewChargingSchedulePeriodType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingScheduleType(b *testing.B) {
	b.ReportAllocs()

	fields := scheduleFields(b)

	for b.Loop() {
		_, err := types.NewChargingScheduleType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfileType(b *testing.B) {
	b.ReportAllocs()

	fields := profileFields(b)

	for b.Loop() {
		_, err := types.NewChargingProfileType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfileType_InvalidStackLevel(b *testing.B) {
	b.ReportAllocs()

	fields := profileFields(b)
	fields.StackLevel = mustInteger(b, benchInvalidStackLevel)

	for b.Loop() {
		_, err := types.NewChargingProfileType(fields)
		if err == nil {
			b.Fatal("error = nil, want a stackLevel error")
		}
	}
}

func BenchmarkChargingProfileTypeChargingSchedule_Copy(b *testing.B) {
	b.ReportAllocs()

	profile, err := types.NewChargingProfileType(profileFields(b))
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		_ = profile.ChargingSchedule()
	}
}

func BenchmarkNewMeterValueType_ManySampled(b *testing.B) {
	b.ReportAllocs()

	sampled := make([]types.SampledValueType, benchSampledCount)

	for index := range sampled {
		value, err := types.NewSampledValueType(types.SampledValueTypeFields{
			Value:            mustDecimal(b, benchSampledValue),
			Context:          nil,
			Measurand:        nil,
			Phase:            nil,
			Location:         nil,
			SignedMeterValue: nil,
			UnitOfMeasure:    nil,
			CustomData:       nil,
		})
		if err != nil {
			b.Fatal(err)
		}

		sampled[index] = value
	}

	fields := types.MeterValueTypeFields{
		Timestamp:    mustDateTime(b),
		SampledValue: sampled,
		CustomData:   nil,
	}

	for b.Loop() {
		_, err := types.NewMeterValueType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewIdTokenInfoType(b *testing.B) {
	b.ReportAllocs()

	fields := types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: new(mustDateTime(b)),
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              []types.Integer{mustInteger(b, benchId)},
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	}

	for b.Loop() {
		_, err := types.NewIdTokenInfoType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
