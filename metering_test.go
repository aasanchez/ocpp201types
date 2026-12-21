//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testVoltage is a sampled voltage.
	testVoltage = "230.1"
	// testMultiplier is a multiplier of a unit of measure.
	testMultiplier = 3
	// testTransactionId is the id of a transaction.
	testTransactionId = "TX-0001"
)

func TestNewUnitOfMeasureType(t *testing.T) {
	t.Parallel()

	unit := must[String20](t)(NewString20("W"))
	multiplier := mustInteger(t, testMultiplier)
	measure := NewUnitOfMeasureType(UnitOfMeasureTypeFields{
		Unit:       &unit,
		Multiplier: &multiplier,
		CustomData: nil,
	})

	if *measure.Unit() != unit || *measure.Multiplier() != multiplier ||
		measure.CustomData() != nil {
		t.Errorf(errAccessorsFmt, measure)
	}

	wantString(t, measure.String(), "UnitOfMeasureType{unit: W, multiplier: 3}")
}

func TestNewSignedMeterValueType(t *testing.T) {
	t.Parallel()

	data := must[String2500](t)(NewString2500("c2lnbmVk"))
	method := must[String50](t)(NewString50("ECDSA-secp256r1-SHA256"))
	encoding := must[String50](t)(NewString50("OCMF"))
	key := must[String2500](t)(NewString2500("a2V5"))

	signed := NewSignedMeterValueType(SignedMeterValueTypeFields{
		SignedMeterData: data,
		SigningMethod:   method,
		EncodingMethod:  encoding,
		PublicKey:       key,
		CustomData:      nil,
	})
	if signed.SignedMeterData() != data || signed.SigningMethod() != method ||
		signed.EncodingMethod() != encoding || signed.PublicKey() != key ||
		signed.CustomData() != nil {
		t.Errorf(errAccessorsFmt, signed)
	}

	wantString(t, signed.String(),
		"SignedMeterValueType{signedMeterData: [8 bytes], "+
			"signingMethod: ECDSA-secp256r1-SHA256, encodingMethod: OCMF, "+
			"publicKey: [4 bytes]}")
}

// sampleFields returns the fields of a SampledValueType with the value
// testVoltage and no optional field.
func sampleFields(t *testing.T) SampledValueTypeFields {
	t.Helper()

	return SampledValueTypeFields{
		Value:            must[Decimal](t)(NewDecimal(testVoltage)),
		Context:          nil,
		Measurand:        nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	}
}

func TestNewSampledValueType(t *testing.T) {
	t.Parallel()

	context := ReadingContextEnumTypeSamplePeriodic
	measurand := MeasurandEnumTypeVoltage
	phase := PhaseEnumTypeL1N
	location := LocationEnumTypeOutlet
	signed := NewSignedMeterValueType(SignedMeterValueTypeFields{
		SignedMeterData: String2500{},
		SigningMethod:   String50{},
		EncodingMethod:  String50{},
		PublicKey:       String2500{},
		CustomData:      nil,
	})
	measure := NewUnitOfMeasureType(UnitOfMeasureTypeFields{
		Unit: nil, Multiplier: nil, CustomData: nil,
	})

	fields := sampleFields(t)
	fields.Context = &context
	fields.Measurand = &measurand
	fields.Phase = &phase
	fields.Location = &location
	fields.SignedMeterValue = &signed
	fields.UnitOfMeasure = &measure

	sample := must[SampledValueType](t)(NewSampledValueType(fields))
	if sample.Value().String() != testVoltage ||
		*sample.Context() != context || *sample.Measurand() != measurand ||
		*sample.Phase() != phase || *sample.Location() != location ||
		sample.SignedMeterValue() == nil || sample.UnitOfMeasure() == nil ||
		sample.CustomData() != nil {
		t.Errorf(errAccessorsFmt, sample)
	}

	wantString(t, sample.String(),
		"SampledValueType{value: 230.1, context: Sample.Periodic, "+
			"measurand: Voltage, phase: L1-N, location: Outlet, "+
			"signedMeterValue: SignedMeterValueType{signedMeterData: "+
			"[0 bytes], signingMethod: , encodingMethod: , "+
			"publicKey: [0 bytes]}, unitOfMeasure: UnitOfMeasureType{}}")
}

func TestNewSampledValueType_Enumerations(t *testing.T) {
	t.Parallel()

	context := ReadingContextEnumType(testUnknownValue)
	measurand := MeasurandEnumType(testUnknownValue)
	phase := PhaseEnumType(testUnknownValue)
	location := LocationEnumType(testUnknownValue)
	fields := sampleFields(t)
	fields.Context = &context
	fields.Measurand = &measurand
	fields.Phase = &phase
	fields.Location = &location

	_, err := NewSampledValueType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"context", "measurand", "phase", "location")
}

func TestNewMeterValueType(t *testing.T) {
	t.Parallel()

	sample := must[SampledValueType](t)(
		NewSampledValueType(sampleFields(t)),
	)
	samples := []SampledValueType{sample}
	timestamp := must[DateTime](t)(NewDateTime(testTimestamp))

	meterValue := must[MeterValueType](t)(NewMeterValueType(
		MeterValueTypeFields{
			Timestamp:    timestamp,
			SampledValue: samples,
			CustomData:   nil,
		},
	))

	samples[firstIndex] = SampledValueType{}
	returned := meterValue.SampledValue()
	returned[firstIndex] = SampledValueType{}

	if meterValue.Timestamp().String() != testTimestamp ||
		meterValue.SampledValue()[firstIndex].String() != sample.String() ||
		meterValue.CustomData() != nil {
		t.Errorf(errAccessorsFmt, meterValue)
	}

	wantString(t, meterValue.String(),
		"MeterValueType{timestamp: 2024-01-15T10:30:00Z, "+
			"sampledValue: [1 item]}")
}

func TestNewMeterValueType_SampledValue(t *testing.T) {
	t.Parallel()

	_, err := NewMeterValueType(MeterValueTypeFields{
		Timestamp:    DateTime{},
		SampledValue: nil,
		CustomData:   nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   sampledValueField,
		Type:    "SampledValueType",
		Value:   "",
		Rule:    sampledValueRule,
		Section: "Datatypes 2.32",
		Err:     ErrEmptyValue,
	})

	phase := PhaseEnumType("")
	fields := sampleFields(t)
	fields.Phase = &phase
	invalid := SampledValueType{
		value:            fields.Value,
		context:          nil,
		measurand:        nil,
		phase:            &phase,
		location:         nil,
		signedMeterValue: nil,
		unitOfMeasure:    nil,
		customData:       nil,
	}

	_, err = NewMeterValueType(MeterValueTypeFields{
		Timestamp:    DateTime{},
		SampledValue: []SampledValueType{invalid},
		CustomData:   nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, "sampledValue[0].phase")
}

func TestNewTransactionType(t *testing.T) {
	t.Parallel()

	state := ChargingStateEnumTypeCharging
	reason := ReasonEnumTypeLocal
	spent := mustInteger(t, testMultiplier)
	remote := mustInteger(t, oneItem)
	transaction := must[TransactionType](t)(NewTransactionType(
		TransactionTypeFields{
			TransactionId: must[IdentifierString36](t)(
				NewIdentifierString36(testTransactionId),
			),
			ChargingState:     &state,
			TimeSpentCharging: &spent,
			StoppedReason:     &reason,
			RemoteStartId:     &remote,
			CustomData:        nil,
		},
	))

	if transaction.TransactionId().Value() != testTransactionId ||
		*transaction.ChargingState() != state ||
		*transaction.TimeSpentCharging() != spent ||
		*transaction.StoppedReason() != reason ||
		*transaction.RemoteStartId() != remote ||
		transaction.CustomData() != nil {
		t.Errorf(errAccessorsFmt, transaction)
	}

	wantString(t, transaction.String(),
		"TransactionType{transactionId: TX-0001, chargingState: Charging, "+
			"timeSpentCharging: 3, stoppedReason: Local, remoteStartId: 1}")

	badState := ChargingStateEnumType(testUnknownValue)
	badReason := ReasonEnumType(testUnknownValue)
	_, err := NewTransactionType(TransactionTypeFields{
		TransactionId:     IdentifierString36{},
		ChargingState:     &badState,
		TimeSpentCharging: nil,
		StoppedReason:     &badReason,
		RemoteStartId:     nil,
		CustomData:        nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue,
		"chargingState", "stoppedReason")
}
