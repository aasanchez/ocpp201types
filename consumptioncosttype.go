package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ConsumptionCostType)(nil)

const (
	// consumptionCostSection is the section of Part 2 that defines
	// ConsumptionCostType.
	consumptionCostSection = "Datatypes 2.19"
	// costField is the spec name of the field cost.
	costField = "cost"
	// costRule is the description of cost in section 2.19, with its
	// cardinality.
	costRule = "Required. This field contains the cost details. " +
		"[cardinality 1..3]"
	// maxCosts is the most items cost can hold (cardinality 1..3).
	maxCosts = 3
)

// ConsumptionCostTypeFields holds the validated fields of a
// [ConsumptionCostType] (section 2.19). Build each field with its own
// constructor; [NewConsumptionCostType] checks them.
type ConsumptionCostTypeFields struct {
	// StartValue is startValue, decimal, 1..1. Spec: "Required. The lowest
	// level of consumption that defines the starting point of this
	// consumption block. The block interval extends to the start of the
	// next interval."
	StartValue Decimal
	// Cost is cost, [CostType], 1..3 (section 2.20). Spec: "Required. This
	// field contains the cost details."
	Cost []CostType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ConsumptionCostType is the OCPP 2.0.1 class ConsumptionCostType. Section
// 2.19 gives it no description; it is used by [SalesTariffEntryType].
//
// Fields: startValue (decimal, 1..1), cost ([CostType], 1..3) and
// customData ([CustomDataType], 0..1).
//
// The zero value ConsumptionCostType{} is not valid: it has no cost.
//
// ConsumptionCostType holds a list (cost), so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.19
// ConsumptionCostType.
type ConsumptionCostType struct {
	startValue Decimal
	cost       []CostType
	customData *CustomDataType
}

// NewConsumptionCostType creates a new [ConsumptionCostType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Cost has 1 to 3 items (section 2.19, cardinality 1..3). An empty
//     list wraps [ErrEmptyValue]; more than 3 items wrap
//     [ErrInvalidValue].
//   - Each item of Cost meets the rules of [CostType]. The Field of each
//     error starts with "cost[i].".
func NewConsumptionCostType(
	fields ConsumptionCostTypeFields,
) (ConsumptionCostType, error) {
	consumption := ConsumptionCostType{
		startValue: fields.StartValue,
		cost:       cloneList(fields.Cost),
		customData: copyPointer(fields.CustomData),
	}

	err := consumption.validate()
	if err != nil {
		return ConsumptionCostType{}, err
	}

	return consumption, nil
}

// StartValue returns startValue (section 2.19).
func (c ConsumptionCostType) StartValue() Decimal {
	return c.startValue
}

// Cost returns a copy of cost (section 2.19). A change to the returned
// slice does not change the [ConsumptionCostType].
func (c ConsumptionCostType) Cost() []CostType {
	return slices.Clone(c.cost)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ConsumptionCostType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ConsumptionCostType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name, and a list only by its length. For example:
//
//	ConsumptionCostType{startValue: 0, cost: [1 item]}
//
// The format may change between releases; do not parse it.
func (c ConsumptionCostType) String() string {
	text := newClassText("ConsumptionCostType")
	text.add("startValue", c.startValue.String())
	text.list(costField, len(c.cost))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ConsumptionCostType] meets the rules of
// section 2.19 and of its costs. It returns nil for every value from
// [NewConsumptionCostType]. For the zero value ConsumptionCostType{}, it
// returns the *ValidationError of cost, which wraps [ErrEmptyValue].
// validate never panics.
func (c ConsumptionCostType) validate() error {
	return errors.Join(
		itemRange(
			costField,
			"CostType",
			costRule,
			consumptionCostSection,
			len(c.cost),
			maxCosts,
		),
		classItems(costField, c.cost),
	)
}
