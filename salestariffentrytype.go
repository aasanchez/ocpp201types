package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SalesTariffEntryType)(nil)

const (
	// salesTariffEntrySection is the section of Part 2 that defines
	// SalesTariffEntryType.
	salesTariffEntrySection = "Datatypes 2.39"
	// ePriceLevelField is the spec name of the field ePriceLevel.
	ePriceLevelField = "ePriceLevel"
	// consumptionCostField is the spec name of the field consumptionCost.
	consumptionCostField = "consumptionCost"
	// consumptionCostRule is the description of consumptionCost in section
	// 2.39, with its cardinality.
	consumptionCostRule = "Optional. Defines additional means for further " +
		"relative price information and/or alternative costs. " +
		"[cardinality 0..3]"
	// maxConsumptionCosts is the most items consumptionCost can hold
	// (cardinality 0..3).
	maxConsumptionCosts = 3
	// minEPriceLevel is the lowest ePriceLevel that its type, "integer, 0
	// <= val", allows.
	minEPriceLevel = 0
)

// SalesTariffEntryTypeFields holds the validated fields of a
// [SalesTariffEntryType] (section 2.39). Build each field with its own
// constructor; [NewSalesTariffEntryType] checks them.
type SalesTariffEntryTypeFields struct {
	// EPriceLevel is ePriceLevel, integer, 0 <= val, 0..1. Spec: "Optional.
	// Defines the price level of this SalesTariffEntry (referring to
	// NumEPriceLevels). Small values for the EPriceLevel represent a
	// cheaper TariffEntry. Large values for the EPriceLevel represent a
	// more expensive TariffEntry." Set it to nil to leave the field absent.
	EPriceLevel *Integer
	// RelativeTimeInterval is relativeTimeInterval,
	// [RelativeTimeIntervalType], 1..1 (section 2.37). Spec: "Required.
	// Defines the time interval the SalesTariffEntry is valid for, based
	// upon relative times."
	RelativeTimeInterval RelativeTimeIntervalType
	// ConsumptionCost is consumptionCost, [ConsumptionCostType], 0..3
	// (section 2.19). Spec: "Optional. Defines additional means for further
	// relative price information and/or alternative costs." Leave it empty
	// to leave the field absent.
	ConsumptionCost []ConsumptionCostType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SalesTariffEntryType is the OCPP 2.0.1 class SalesTariffEntryType.
// Section 2.39 gives it no description; it is used by [SalesTariffType].
//
// Fields: ePriceLevel (integer, 0 <= val, 0..1), relativeTimeInterval
// ([RelativeTimeIntervalType], 1..1), consumptionCost
// ([ConsumptionCostType], 0..3) and customData ([CustomDataType], 0..1).
//
// Not checked, because a type cannot know it: whether ePriceLevel is below
// numEPriceLevels of the [SalesTariffType] that holds the entry. The JSON
// schema gives consumptionCost at least one item (minItems 1); an empty
// list means the field is absent.
//
// SalesTariffEntryType holds a list (consumptionCost), so == does not
// compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.39
// SalesTariffEntryType.
type SalesTariffEntryType struct {
	ePriceLevel          *Integer
	relativeTimeInterval RelativeTimeIntervalType
	consumptionCost      []ConsumptionCostType
	customData           *CustomDataType
}

// NewSalesTariffEntryType creates a new [SalesTariffEntryType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EPriceLevel, when set, is 0 or more (section 2.39, "integer, 0 <=
//     val"). A negative value wraps [ErrInvalidValue].
//   - ConsumptionCost has at most 3 items (section 2.39, cardinality
//     0..3). More items wrap [ErrInvalidValue].
//   - Each item of ConsumptionCost meets the rules of
//     [ConsumptionCostType]. The Field of each error starts with
//     "consumptionCost[i].".
//
// RelativeTimeInterval needs no check: every [RelativeTimeIntervalType]
// value, including the zero value, is valid.
func NewSalesTariffEntryType(
	fields SalesTariffEntryTypeFields,
) (SalesTariffEntryType, error) {
	err := errors.Join(
		integerRange(
			ePriceLevelField,
			"integer, 0 <= val",
			"0 <= val",
			salesTariffEntrySection,
			fields.EPriceLevel,
			minEPriceLevel,
			integerMax,
		),
		maxItems(
			consumptionCostField,
			"ConsumptionCostType",
			consumptionCostRule,
			salesTariffEntrySection,
			len(fields.ConsumptionCost),
			maxConsumptionCosts,
		),
		classItems(consumptionCostField, fields.ConsumptionCost),
	)
	if err != nil {
		return SalesTariffEntryType{}, err
	}

	return SalesTariffEntryType{
		ePriceLevel:          copyPointer(fields.EPriceLevel),
		relativeTimeInterval: fields.RelativeTimeInterval,
		consumptionCost:      cloneList(fields.ConsumptionCost),
		customData:           copyPointer(fields.CustomData),
	}, nil
}

// EPriceLevel returns a copy of ePriceLevel (section 2.39), 0 or more, or
// nil if the field is absent.
func (s SalesTariffEntryType) EPriceLevel() *Integer {
	return copyPointer(s.ePriceLevel)
}

// RelativeTimeInterval returns relativeTimeInterval (section 2.39).
func (s SalesTariffEntryType) RelativeTimeInterval() RelativeTimeIntervalType {
	return s.relativeTimeInterval
}

// ConsumptionCost returns a copy of consumptionCost (section 2.39), or nil
// if the field is absent. A change to the returned slice does not change
// the [SalesTariffEntryType].
func (s SalesTariffEntryType) ConsumptionCost() []ConsumptionCostType {
	return slices.Clone(s.consumptionCost)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SalesTariffEntryType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SalesTariffEntryType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name, and a list only by its length. For example:
//
//	SalesTariffEntryType{ePriceLevel: 1, relativeTimeInterval:
//	RelativeTimeIntervalType{start: 0}, consumptionCost: [1 item]}
//
// The format may change between releases; do not parse it.
func (s SalesTariffEntryType) String() string {
	text := newClassText("SalesTariffEntryType")
	addOptional(text, ePriceLevelField, s.ePriceLevel)
	text.add("relativeTimeInterval", s.relativeTimeInterval.String())
	text.list(consumptionCostField, len(s.consumptionCost))
	addOptional(text, "customData", s.customData)

	return text.String()
}
