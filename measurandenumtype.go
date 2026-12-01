package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MeasurandEnumType("")

// MeasurandEnumType is the OCPP 2.0.1 enumeration MeasurandEnumType:
// "Allowable values of the optional "measurand" field of a Value element, as
// used in MeterValuesRequest and TransactionEventRequest with eventTypes
// Started, Ended and Updated. Default value of "measurand" is always
// "Energy.Active.Import.Register". Note 1: Two measurands (Current.Offered
// and Power.Offered) are available that are strictly speaking no measured
// values. They indicate the maximum amount of current/power that is being
// offered to the EV and are intended for use in smart charging applications.
// Note 2: Import is energy flow from the Grid to the Charging Station, EV or
// other load. Export is energy flow from the EV to the Charging Station
// and/or from the Charging Station to the Grid. Except in the case of a meter
// replacement, all "Register" values relating to a single charging
// transaction, or a non-transactional consumer (e.g. Charging Station
// internal power supply, overall supply) MUST be monotonically increasing in
// time. Note 3: The actual quantity of energy corresponding to a reported
// ".Register" value is computed as the register value in question minus the
// register value recorded/reported at the start of the transaction or other
// relevant starting reference point in time. For improved auditability,
// ".Register" values SHOULD be reported exactly as they are directly read
// from a non-volatile register in the electrical metering hardware, and
// SHOULD NOT be re-based to zero at the start of transactions. This allows
// any "missing energy" between sequential transactions, due to hardware
// fault, meter replacement, mis-wiring, fraud, etc. to be identified, by
// allowing the CSMS to confirm that the starting register value of any
// transaction is identical to the finishing register value of the preceding
// transaction on the same connector."
//
// Part 2 says that MeasurandEnumType is used by: Common:SampledValueType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.50
// MeasurandEnumType.
type MeasurandEnumType string

// [MeasurandEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.50.
const (
	// MeasurandEnumTypeCurrentExport is "Current.Export": "Instantaneous
	// current flow from EV"
	MeasurandEnumTypeCurrentExport MeasurandEnumType = "Current.Export"
	// MeasurandEnumTypeCurrentImport is "Current.Import": "Instantaneous
	// current flow to EV"
	MeasurandEnumTypeCurrentImport MeasurandEnumType = "Current.Import"
	// MeasurandEnumTypeCurrentOffered is "Current.Offered": "Maximum current
	// offered to EV"
	MeasurandEnumTypeCurrentOffered MeasurandEnumType = "Current.Offered"
	// MeasurandEnumTypeEnergyActiveExportRegister is
	// "Energy.Active.Export.Register": "Numerical value read from the "active
	// electrical energy" (Wh or kWh) register of the (most authoritative)
	// electrical meter measuring energy exported (to the grid)."
	MeasurandEnumTypeEnergyActiveExportRegister MeasurandEnumType = "Energy.Active.Export.Register"
	// MeasurandEnumTypeEnergyActiveImportRegister is
	// "Energy.Active.Import.Register": "Numerical value read from the "active
	// electrical energy" (Wh or kWh) register of the (most authoritative)
	// electrical meter measuring energy imported (from the grid supply)."
	MeasurandEnumTypeEnergyActiveImportRegister MeasurandEnumType = "Energy.Active.Import.Register"
	// MeasurandEnumTypeEnergyReactiveExportRegister is
	// "Energy.Reactive.Export.Register": "Numerical value read from the
	// "reactive electrical energy" (varh or kvarh) register of the (most
	// authoritative) electrical meter measuring energy exported (to the
	// grid)."
	MeasurandEnumTypeEnergyReactiveExportRegister MeasurandEnumType = "Energy.Reactive.Export.Register"
	// MeasurandEnumTypeEnergyReactiveImportRegister is
	// "Energy.Reactive.Import.Register": "Numerical value read from the
	// "reactive electrical energy" (varh or kvarh) register of the (most
	// authoritative) electrical meter measuring energy imported (from the
	// grid supply)."
	MeasurandEnumTypeEnergyReactiveImportRegister MeasurandEnumType = "Energy.Reactive.Import.Register"
	// MeasurandEnumTypeEnergyActiveExportInterval is
	// "Energy.Active.Export.Interval": "Absolute amount of "active electrical
	// energy" (Wh or kWh) exported (to the grid) during an associated time
	// "interval", specified by a Metervalues ReadingContext, and applicable
	// interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyActiveExportInterval MeasurandEnumType = "Energy.Active.Export.Interval"
	// MeasurandEnumTypeEnergyActiveImportInterval is
	// "Energy.Active.Import.Interval": "Absolute amount of "active electrical
	// energy" (Wh or kWh) imported (from the grid supply) during an
	// associated time "interval", specified by a Metervalues ReadingContext,
	// and applicable interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyActiveImportInterval MeasurandEnumType = "Energy.Active.Import.Interval"
	// MeasurandEnumTypeEnergyActiveNet is "Energy.Active.Net": "Numerical
	// value read from the “net active electrical energy" (Wh or kWh)
	// register."
	MeasurandEnumTypeEnergyActiveNet MeasurandEnumType = "Energy.Active.Net"
	// MeasurandEnumTypeEnergyReactiveExportInterval is
	// "Energy.Reactive.Export.Interval": "Absolute amount of "reactive
	// electrical energy" (varh or kvarh) exported (to the grid) during an
	// associated time "interval", specified by a Metervalues ReadingContext,
	// and applicable interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyReactiveExportInterval MeasurandEnumType = "Energy.Reactive.Export.Interval"
	// MeasurandEnumTypeEnergyReactiveImportInterval is
	// "Energy.Reactive.Import.Interval": "Absolute amount of "reactive
	// electrical energy" (varh or kvarh) imported (from the grid supply)
	// during an associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration values
	// (in seconds) for ClockAlignedDataInterval and
	// TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyReactiveImportInterval MeasurandEnumType = "Energy.Reactive.Import.Interval"
	// MeasurandEnumTypeEnergyReactiveNet is "Energy.Reactive.Net": "Numerical
	// value read from the “net reactive electrical energy" (varh or kvarh)
	// register."
	MeasurandEnumTypeEnergyReactiveNet MeasurandEnumType = "Energy.Reactive.Net"
	// MeasurandEnumTypeEnergyApparentNet is "Energy.Apparent.Net": "Numerical
	// value read from the "apparent electrical energy" (VAh or kVAh)
	// register."
	MeasurandEnumTypeEnergyApparentNet MeasurandEnumType = "Energy.Apparent.Net"
	// MeasurandEnumTypeEnergyApparentImport is "Energy.Apparent.Import":
	// "Numerical value read from the "apparent electrical import energy" (VAh
	// or kVAh) register."
	MeasurandEnumTypeEnergyApparentImport MeasurandEnumType = "Energy.Apparent.Import"
	// MeasurandEnumTypeEnergyApparentExport is "Energy.Apparent.Export":
	// "Numerical value read from the "apparent electrical export energy" (VAh
	// or kVAh) register."
	MeasurandEnumTypeEnergyApparentExport MeasurandEnumType = "Energy.Apparent.Export"
	// MeasurandEnumTypeFrequency is "Frequency": "Instantaneous reading of
	// powerline frequency"
	MeasurandEnumTypeFrequency MeasurandEnumType = "Frequency"
	// MeasurandEnumTypePowerActiveExport is "Power.Active.Export":
	// "Instantaneous active power exported by EV. (W or kW)"
	MeasurandEnumTypePowerActiveExport MeasurandEnumType = "Power.Active.Export"
	// MeasurandEnumTypePowerActiveImport is "Power.Active.Import":
	// "Instantaneous active power imported by EV. (W or kW)"
	MeasurandEnumTypePowerActiveImport MeasurandEnumType = "Power.Active.Import"
	// MeasurandEnumTypePowerFactor is "Power.Factor": "Instantaneous power
	// factor of total energy flow"
	MeasurandEnumTypePowerFactor MeasurandEnumType = "Power.Factor"
	// MeasurandEnumTypePowerOffered is "Power.Offered": "Maximum power
	// offered to EV"
	MeasurandEnumTypePowerOffered MeasurandEnumType = "Power.Offered"
	// MeasurandEnumTypePowerReactiveExport is "Power.Reactive.Export":
	// "Instantaneous reactive power exported by EV. (var or kvar)"
	MeasurandEnumTypePowerReactiveExport MeasurandEnumType = "Power.Reactive.Export"
	// MeasurandEnumTypePowerReactiveImport is "Power.Reactive.Import":
	// "Instantaneous reactive power imported by EV. (var or kvar)"
	MeasurandEnumTypePowerReactiveImport MeasurandEnumType = "Power.Reactive.Import"
	// MeasurandEnumTypeSoC is "SoC": "State of charge of charging vehicle in
	// percentage"
	MeasurandEnumTypeSoC MeasurandEnumType = "SoC"
	// MeasurandEnumTypeVoltage is "Voltage": "Instantaneous DC or AC RMS
	// supply voltage. For location = Inlet and evseId = 0: voltage at
	// charging station grid connection. For location = Outlet and evseId > 0:
	// voltage at EVSE outlet towards the EV."
	MeasurandEnumTypeVoltage MeasurandEnumType = "Voltage"
)

// IsValid reports whether the value is one of the [MeasurandEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.50.
func (m MeasurandEnumType) IsValid() bool {
	switch m {
	case MeasurandEnumTypeCurrentExport,
		MeasurandEnumTypeCurrentImport,
		MeasurandEnumTypeCurrentOffered,
		MeasurandEnumTypeEnergyActiveExportRegister,
		MeasurandEnumTypeEnergyActiveImportRegister,
		MeasurandEnumTypeEnergyReactiveExportRegister,
		MeasurandEnumTypeEnergyReactiveImportRegister,
		MeasurandEnumTypeEnergyActiveExportInterval,
		MeasurandEnumTypeEnergyActiveImportInterval,
		MeasurandEnumTypeEnergyActiveNet,
		MeasurandEnumTypeEnergyReactiveExportInterval,
		MeasurandEnumTypeEnergyReactiveImportInterval,
		MeasurandEnumTypeEnergyReactiveNet,
		MeasurandEnumTypeEnergyApparentNet,
		MeasurandEnumTypeEnergyApparentImport,
		MeasurandEnumTypeEnergyApparentExport,
		MeasurandEnumTypeFrequency,
		MeasurandEnumTypePowerActiveExport,
		MeasurandEnumTypePowerActiveImport,
		MeasurandEnumTypePowerFactor,
		MeasurandEnumTypePowerOffered,
		MeasurandEnumTypePowerReactiveExport,
		MeasurandEnumTypePowerReactiveImport,
		MeasurandEnumTypeSoC,
		MeasurandEnumTypeVoltage:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MeasurandEnumType) String() string {
	return string(m)
}

// ParseMeasurandEnumType returns the [MeasurandEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.50. The match is case-sensitive and input is not trimmed. For
// example, ParseMeasurandEnumType("Current.Export") returns
// MeasurandEnumTypeCurrentExport, but
// ParseMeasurandEnumType("current.export") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MeasurandEnumType values of section 3.50.
func ParseMeasurandEnumType(
	input string,
) (MeasurandEnumType, error) {
	return parseEnum[MeasurandEnumType](
		input,
		"MeasurandEnumType",
		"Enumerations 3.50",
	)
}
