package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CostType)(nil)

const (
	// costSection is the section of Part 2 that defines CostType.
	costSection = "Datatypes 2.20"
	// costKindField is the spec name of the field costKind.
	costKindField = "costKind"
	// amountMultiplierField is the spec name of the field amountMultiplier.
	amountMultiplierField = "amountMultiplier"
	// amountMultiplierRule is the description of amountMultiplier in
	// section 2.20. It states the range -3 to 3.
	amountMultiplierRule = "Optional. Values: -3..3, The amountMultiplier " +
		"defines the exponent to base 10 (dec). The final value is " +
		"determined by: amount * 10 ^ amountMultiplier"
	// minAmountMultiplier and maxAmountMultiplier are the range of
	// amountMultiplier (section 2.20).
	minAmountMultiplier = -3
	maxAmountMultiplier = 3
)

// CostTypeFields holds the validated fields of a [CostType] (section 2.20).
// Build each field with its own constructor; [NewCostType] checks them.
type CostTypeFields struct {
	// CostKind is costKind, [CostKindEnumType], 1..1 (section 3.24). Spec:
	// "Required. The kind of cost referred to in the message element
	// amount"
	CostKind CostKindEnumType
	// Amount is amount, integer, 1..1. Spec: "Required. The estimated or
	// actual cost per kWh"
	Amount Integer
	// AmountMultiplier is amountMultiplier, integer, 0..1. Spec: "Optional.
	// Values: -3..3, The amountMultiplier defines the exponent to base 10
	// (dec). The final value is determined by: amount * 10 ^
	// amountMultiplier" Set it to nil to leave the field absent.
	AmountMultiplier *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CostType is the OCPP 2.0.1 class CostType. Section 2.20 gives it no
// description; it is used by [ConsumptionCostType].
//
// Fields: costKind ([CostKindEnumType], 1..1), amount (integer, 1..1),
// amountMultiplier (integer, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value CostType{} is not valid: it has no costKind.
//
// Do not compare two CostType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.20 CostType.
type CostType struct {
	costKind         CostKindEnumType
	amount           Integer
	amountMultiplier *Integer
	customData       *CustomDataType
}

// NewCostType creates a new [CostType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - CostKind is a [CostKindEnumType] value (sections 2.20 and 3.24):
//     "Required". An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - AmountMultiplier, when set, is -3 to 3: "Values: -3..3". Any other
//     value wraps [ErrInvalidValue].
func NewCostType(fields CostTypeFields) (CostType, error) {
	cost := CostType{
		costKind:         fields.CostKind,
		amount:           fields.Amount,
		amountMultiplier: copyPointer(fields.AmountMultiplier),
		customData:       copyPointer(fields.CustomData),
	}

	err := cost.validate()
	if err != nil {
		return CostType{}, err
	}

	return cost, nil
}

// CostKind returns costKind (section 2.20).
func (c CostType) CostKind() CostKindEnumType {
	return c.costKind
}

// Amount returns amount (section 2.20).
func (c CostType) Amount() Integer {
	return c.amount
}

// AmountMultiplier returns a copy of amountMultiplier (section 2.20), -3
// to 3, or nil if the field is absent.
func (c CostType) AmountMultiplier() *Integer {
	return copyPointer(c.amountMultiplier)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CostType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CostType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	CostType{costKind: CarbonDioxideEmission, amount: 120,
//	amountMultiplier: -1}
//
// The format may change between releases; do not parse it.
func (c CostType) String() string {
	text := newClassText("CostType")
	text.add(costKindField, c.costKind.String())
	text.add("amount", c.amount.String())
	addOptional(text, amountMultiplierField, c.amountMultiplier)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CostType] meets the rules of section 2.20.
// It returns nil for every value from [NewCostType]. For the zero value
// CostType{}, it returns the *ValidationError of costKind, which wraps
// [ErrEmptyValue]. validate never panics.
func (c CostType) validate() error {
	return errors.Join(
		requiredEnum(
			costKindField,
			"CostKindEnumType",
			c.costKind,
			"Required. The kind of cost referred to in the message element "+
				"amount",
			costSection,
			"Enumerations 3.24",
		),
		integerRange(
			amountMultiplierField,
			integerType,
			amountMultiplierRule,
			costSection,
			c.amountMultiplier,
			minAmountMultiplier,
			maxAmountMultiplier,
		),
	)
}
