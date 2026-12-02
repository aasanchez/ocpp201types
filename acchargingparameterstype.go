package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ACChargingParametersType)(nil)

// ACChargingParametersTypeFields holds the validated fields of an
// [ACChargingParametersType] (section 2.1). Build each field with its own
// constructor; [NewACChargingParametersType] checks them.
type ACChargingParametersTypeFields struct {
	// EnergyAmount is energyAmount, integer, 1..1. Spec: "Required. Amount
	// of energy requested (in Wh). This includes energy required for
	// preconditioning."
	EnergyAmount Integer
	// EvMinCurrent is evMinCurrent, integer, 1..1. Spec: "Required. Minimum
	// current (amps) supported by the electric vehicle (per phase)."
	EvMinCurrent Integer
	// EvMaxCurrent is evMaxCurrent, integer, 1..1. Spec: "Required. Maximum
	// current (amps) supported by the electric vehicle (per phase).
	// Includes cable capacity."
	EvMaxCurrent Integer
	// EvMaxVoltage is evMaxVoltage, integer, 1..1. Spec: "Required. Maximum
	// voltage supported by the electric vehicle"
	EvMaxVoltage Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ACChargingParametersType is the OCPP 2.0.1 class
// ACChargingParametersType: "EV AC charging parameters." It is used by
// [ChargingNeedsType].
//
// Fields: energyAmount (integer, 1..1), evMinCurrent (integer, 1..1),
// evMaxCurrent (integer, 1..1), evMaxVoltage (integer, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Not checked, because section 2.1 describes the values but states no rule
// for them: the units (Wh, amps) and whether evMinCurrent is at most
// evMaxCurrent.
//
// Do not compare two ACChargingParametersType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.1
// ACChargingParametersType.
type ACChargingParametersType struct {
	energyAmount Integer
	evMinCurrent Integer
	evMaxCurrent Integer
	evMaxVoltage Integer
	customData   *CustomDataType
}

// NewACChargingParametersType creates a new [ACChargingParametersType] from
// validated fields (section 2.1). It cannot fail: section 2.1 states no
// rule beyond the field types, and every [Integer] value is valid.
func NewACChargingParametersType(
	fields ACChargingParametersTypeFields,
) ACChargingParametersType {
	return ACChargingParametersType{
		energyAmount: fields.EnergyAmount,
		evMinCurrent: fields.EvMinCurrent,
		evMaxCurrent: fields.EvMaxCurrent,
		evMaxVoltage: fields.EvMaxVoltage,
		customData:   copyPointer(fields.CustomData),
	}
}

// EnergyAmount returns energyAmount (section 2.1), in Wh.
func (a ACChargingParametersType) EnergyAmount() Integer {
	return a.energyAmount
}

// EvMinCurrent returns evMinCurrent (section 2.1), in amps per phase.
func (a ACChargingParametersType) EvMinCurrent() Integer {
	return a.evMinCurrent
}

// EvMaxCurrent returns evMaxCurrent (section 2.1), in amps per phase.
func (a ACChargingParametersType) EvMaxCurrent() Integer {
	return a.evMaxCurrent
}

// EvMaxVoltage returns evMaxVoltage (section 2.1).
func (a ACChargingParametersType) EvMaxVoltage() Integer {
	return a.evMaxVoltage
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a ACChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [ACChargingParametersType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	ACChargingParametersType{energyAmount: 20000, evMinCurrent: 6,
//	evMaxCurrent: 32, evMaxVoltage: 400}
//
// The format may change between releases; do not parse it.
func (a ACChargingParametersType) String() string {
	text := newClassText("ACChargingParametersType")
	text.add("energyAmount", a.energyAmount.String())
	text.add("evMinCurrent", a.evMinCurrent.String())
	text.add(evMaxCurrentField, a.evMaxCurrent.String())
	text.add(evMaxVoltageField, a.evMaxVoltage.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
