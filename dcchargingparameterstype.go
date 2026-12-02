package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DCChargingParametersType)(nil)

const (
	// dcChargingParametersSection is the section of Part 2 that defines
	// DCChargingParametersType.
	dcChargingParametersSection = "Datatypes 2.21"
	// percentType is the field type that section 2.21 gives stateOfCharge,
	// fullSoC and bulkSoC.
	percentType = "integer, 0 <= val <= 100"
	// minPercent and maxPercent are the range of percentType.
	minPercent = 0
	maxPercent = 100
	// evMaxCurrentField is the spec name of the field evMaxCurrent.
	evMaxCurrentField = "evMaxCurrent"
	// evMaxVoltageField is the spec name of the field evMaxVoltage.
	evMaxVoltageField = "evMaxVoltage"
	// stateOfChargeField is the spec name of the field stateOfCharge.
	stateOfChargeField = "stateOfCharge"
	// fullSoCField is the spec name of the field fullSoC.
	fullSoCField = "fullSoC"
	// bulkSoCField is the spec name of the field bulkSoC.
	bulkSoCField = "bulkSoC"
)

// DCChargingParametersTypeFields holds the validated fields of a
// [DCChargingParametersType] (section 2.21). Build each field with its own
// constructor; [NewDCChargingParametersType] checks them.
type DCChargingParametersTypeFields struct {
	// EvMaxCurrent is evMaxCurrent, integer, 1..1. Spec: "Required. Maximum
	// current (amps) supported by the electric vehicle. Includes cable
	// capacity."
	EvMaxCurrent Integer
	// EvMaxVoltage is evMaxVoltage, integer, 1..1. Spec: "Required. Maximum
	// voltage supported by the electric vehicle"
	EvMaxVoltage Integer
	// EnergyAmount is energyAmount, integer, 0..1. Spec: "Optional. Amount
	// of energy requested (in Wh). This inludes energy required for
	// preconditioning." Set it to nil to leave the field absent.
	EnergyAmount *Integer
	// EvMaxPower is evMaxPower, integer, 0..1. Spec: "Optional. Maximum
	// power (in W) supported by the electric vehicle. Required for DC
	// charging." Set it to nil to leave the field absent.
	EvMaxPower *Integer
	// StateOfCharge is stateOfCharge, integer, 0 <= val <= 100, 0..1. Spec:
	// "Optional. Energy available in the battery (in percent of the battery
	// capacity)" Set it to nil to leave the field absent.
	StateOfCharge *Integer
	// EvEnergyCapacity is evEnergyCapacity, integer, 0..1. Spec: "Optional.
	// Capacity of the electric vehicle battery (in Wh)" Set it to nil to
	// leave the field absent.
	EvEnergyCapacity *Integer
	// FullSoC is fullSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Percentage of SoC at which the EV considers the battery fully
	// charged. (possible values: 0 - 100)" Set it to nil to leave the field
	// absent.
	FullSoC *Integer
	// BulkSoC is bulkSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Percentage of SoC at which the EV considers a fast charging process
	// to end. (possible values: 0 - 100)" Set it to nil to leave the field
	// absent.
	BulkSoC *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DCChargingParametersType is the OCPP 2.0.1 class
// DCChargingParametersType: "EV DC charging parameters" It is used by
// [ChargingNeedsType].
//
// Fields: evMaxCurrent (integer, 1..1), evMaxVoltage (integer, 1..1),
// energyAmount (integer, 0..1), evMaxPower (integer, 0..1), stateOfCharge
// (integer, 0 <= val <= 100, 0..1), evEnergyCapacity (integer, 0..1),
// fullSoC (integer, 0 <= val <= 100, 0..1), bulkSoC (integer, 0 <= val <=
// 100, 0..1) and customData ([CustomDataType], 0..1).
//
// Not checked, because section 2.21 describes the values but states no
// rule for them: the units (amps, Wh, W). The sentence on evMaxPower
// ("Required for DC charging.") does not make the field required: section
// 2.21 gives it the cardinality 0..1, and this whole class holds DC
// charging parameters.
//
// Do not compare two DCChargingParametersType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.21
// DCChargingParametersType.
type DCChargingParametersType struct {
	evMaxCurrent     Integer
	evMaxVoltage     Integer
	energyAmount     *Integer
	evMaxPower       *Integer
	stateOfCharge    *Integer
	evEnergyCapacity *Integer
	fullSoC          *Integer
	bulkSoC          *Integer
	customData       *CustomDataType
}

// NewDCChargingParametersType creates a new [DCChargingParametersType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]:
//   - StateOfCharge, when set, is from 0 to 100 (section 2.21, "integer, 0
//     <= val <= 100").
//   - FullSoC, when set, is from 0 to 100 (section 2.21).
//   - BulkSoC, when set, is from 0 to 100 (section 2.21).
func NewDCChargingParametersType(
	fields DCChargingParametersTypeFields,
) (DCChargingParametersType, error) {
	err := errors.Join(
		optionalPercent(stateOfChargeField, fields.StateOfCharge),
		optionalPercent(fullSoCField, fields.FullSoC),
		optionalPercent(bulkSoCField, fields.BulkSoC),
	)
	if err != nil {
		return DCChargingParametersType{}, err
	}

	return DCChargingParametersType{
		evMaxCurrent:     fields.EvMaxCurrent,
		evMaxVoltage:     fields.EvMaxVoltage,
		energyAmount:     copyPointer(fields.EnergyAmount),
		evMaxPower:       copyPointer(fields.EvMaxPower),
		stateOfCharge:    copyPointer(fields.StateOfCharge),
		evEnergyCapacity: copyPointer(fields.EvEnergyCapacity),
		fullSoC:          copyPointer(fields.FullSoC),
		bulkSoC:          copyPointer(fields.BulkSoC),
		customData:       copyPointer(fields.CustomData),
	}, nil
}

// EvMaxCurrent returns evMaxCurrent (section 2.21), in amps.
func (d DCChargingParametersType) EvMaxCurrent() Integer {
	return d.evMaxCurrent
}

// EvMaxVoltage returns evMaxVoltage (section 2.21).
func (d DCChargingParametersType) EvMaxVoltage() Integer {
	return d.evMaxVoltage
}

// EnergyAmount returns a copy of energyAmount (section 2.21), in Wh, or nil
// if the field is absent.
func (d DCChargingParametersType) EnergyAmount() *Integer {
	return copyPointer(d.energyAmount)
}

// EvMaxPower returns a copy of evMaxPower (section 2.21), in W, or nil if
// the field is absent.
func (d DCChargingParametersType) EvMaxPower() *Integer {
	return copyPointer(d.evMaxPower)
}

// StateOfCharge returns a copy of stateOfCharge (section 2.21), a percent
// from 0 to 100, or nil if the field is absent.
func (d DCChargingParametersType) StateOfCharge() *Integer {
	return copyPointer(d.stateOfCharge)
}

// EvEnergyCapacity returns a copy of evEnergyCapacity (section 2.21), in
// Wh, or nil if the field is absent.
func (d DCChargingParametersType) EvEnergyCapacity() *Integer {
	return copyPointer(d.evEnergyCapacity)
}

// FullSoC returns a copy of fullSoC (section 2.21), a percent from 0 to
// 100, or nil if the field is absent.
func (d DCChargingParametersType) FullSoC() *Integer {
	return copyPointer(d.fullSoC)
}

// BulkSoC returns a copy of bulkSoC (section 2.21), a percent from 0 to
// 100, or nil if the field is absent.
func (d DCChargingParametersType) BulkSoC() *Integer {
	return copyPointer(d.bulkSoC)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DCChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DCChargingParametersType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	DCChargingParametersType{evMaxCurrent: 200, evMaxVoltage: 800,
//	stateOfCharge: 40}
//
// The format may change between releases; do not parse it.
func (d DCChargingParametersType) String() string {
	text := newClassText("DCChargingParametersType")
	text.add(evMaxCurrentField, d.evMaxCurrent.String())
	text.add(evMaxVoltageField, d.evMaxVoltage.String())
	addOptional(text, "energyAmount", d.energyAmount)
	addOptional(text, "evMaxPower", d.evMaxPower)
	addOptional(text, stateOfChargeField, d.stateOfCharge)
	addOptional(text, "evEnergyCapacity", d.evEnergyCapacity)
	addOptional(text, fullSoCField, d.fullSoC)
	addOptional(text, bulkSoCField, d.bulkSoC)
	addOptional(text, "customData", d.customData)

	return text.String()
}

// optionalPercent checks an optional field of section 2.21 whose type is
// "integer, 0 <= val <= 100". It returns nil when the field is absent
// (value is nil) or holds a value from 0 to 100. Otherwise it returns a
// [*ValidationError] that wraps [ErrInvalidValue].
func optionalPercent(field string, value *Integer) error {
	if value == nil {
		return nil
	}

	number := value.Value()
	if number >= minPercent && number <= maxPercent {
		return nil
	}

	return invalidValue(
		field,
		percentType,
		value.String(),
		"0 <= val <= 100",
		dcChargingParametersSection,
	)
}
