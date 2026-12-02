package ocpp201types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SalesTariffType)(nil)

const (
	// salesTariffEntryField is the spec name of the field salesTariffEntry.
	salesTariffEntryField = "salesTariffEntry"
	// salesTariffEntryRule is the description of salesTariffEntry in
	// section 2.40, with its cardinality.
	salesTariffEntryRule = "Required. Encapsulating element describing all " +
		"relevant details for one time interval of the SalesTariff. The " +
		"number of SalesTariffEntry elements is limited by the parameter " +
		"maxScheduleTuples. [cardinality 1..1024]"
	// maxScheduleItems is the most items salesTariffEntry (section 2.40)
	// and chargingSchedulePeriod of ChargingScheduleType (section 2.12) can
	// hold (cardinality 1..1024).
	maxScheduleItems = 1024
)

// SalesTariffTypeFields holds the validated fields of a [SalesTariffType]
// (section 2.40). Build each field with its own constructor;
// [NewSalesTariffType] checks them.
type SalesTariffTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. SalesTariff identifier used
	// to identify one sales tariff. An SAID remains a unique identifier for
	// one schedule throughout a charging session."
	Id Integer
	// SalesTariffDescription is salesTariffDescription, string[0..32],
	// 0..1. Spec: "Optional. A human readable title/short description of
	// the sales tariff e.g. for HMI display purposes." Set it to nil to
	// leave the field absent.
	SalesTariffDescription *String32
	// NumEPriceLevels is numEPriceLevels, integer, 0..1. Spec: "Optional.
	// Defines the overall number of distinct price levels used across all
	// provided SalesTariff elements." Set it to nil to leave the field
	// absent.
	NumEPriceLevels *Integer
	// SalesTariffEntry is salesTariffEntry, [SalesTariffEntryType],
	// 1..1024 (section 2.39). Spec: "Required. Encapsulating element
	// describing all relevant details for one time interval of the
	// SalesTariff. The number of SalesTariffEntry elements is limited by
	// the parameter maxScheduleTuples."
	SalesTariffEntry []SalesTariffEntryType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SalesTariffType is the OCPP 2.0.1 class SalesTariffType. Section 2.40
// notes: "This dataType is based on dataTypes from ISO 15118-2." It is
// used by [ChargingScheduleType].
//
// Fields: id (integer, 1..1), salesTariffDescription (string[0..32],
// 0..1), numEPriceLevels (integer, 0..1), salesTariffEntry
// ([SalesTariffEntryType], 1..1024) and customData ([CustomDataType],
// 0..1).
//
// The zero value SalesTariffType{} is not valid: it has no
// salesTariffEntry.
//
// Not checked, because a type cannot know it: the parameter
// maxScheduleTuples, which can limit salesTariffEntry to fewer than 1024
// items, and whether an id stays unique during a charging session.
//
// SalesTariffType holds a list (salesTariffEntry), so == does not compile
// for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.40
// SalesTariffType.
type SalesTariffType struct {
	id                     Integer
	salesTariffDescription *String32
	numEPriceLevels        *Integer
	salesTariffEntry       []SalesTariffEntryType
	customData             *CustomDataType
}

// NewSalesTariffType creates a new [SalesTariffType] from validated fields.
//
// It returns a [*ValidationError] for the field "salesTariffEntry" if:
//   - SalesTariffEntry is empty (section 2.40, cardinality 1..1024). The
//     error wraps [ErrEmptyValue].
//   - SalesTariffEntry has more than 1024 items. The error wraps
//     [ErrInvalidValue].
//
// The items of SalesTariffEntry need no check: every
// [SalesTariffEntryType] from [NewSalesTariffEntryType], and the zero
// value, is valid.
func NewSalesTariffType(fields SalesTariffTypeFields) (SalesTariffType, error) {
	tariff := SalesTariffType{
		id:                     fields.Id,
		salesTariffDescription: copyPointer(fields.SalesTariffDescription),
		numEPriceLevels:        copyPointer(fields.NumEPriceLevels),
		salesTariffEntry:       cloneList(fields.SalesTariffEntry),
		customData:             copyPointer(fields.CustomData),
	}

	err := tariff.validate()
	if err != nil {
		return SalesTariffType{}, err
	}

	return tariff, nil
}

// Id returns id (section 2.40).
func (s SalesTariffType) Id() Integer {
	return s.id
}

// SalesTariffDescription returns a copy of salesTariffDescription (section
// 2.40), or nil if the field is absent.
func (s SalesTariffType) SalesTariffDescription() *String32 {
	return copyPointer(s.salesTariffDescription)
}

// NumEPriceLevels returns a copy of numEPriceLevels (section 2.40), or nil
// if the field is absent.
func (s SalesTariffType) NumEPriceLevels() *Integer {
	return copyPointer(s.numEPriceLevels)
}

// SalesTariffEntry returns a copy of salesTariffEntry (section 2.40). A
// change to the returned slice does not change the [SalesTariffType].
func (s SalesTariffType) SalesTariffEntry() []SalesTariffEntryType {
	return slices.Clone(s.salesTariffEntry)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SalesTariffType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SalesTariffType] for debugging. It
// lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	SalesTariffType{id: 1, salesTariffDescription: Night tariff,
//	salesTariffEntry: [2 items]}
//
// The format may change between releases; do not parse it.
func (s SalesTariffType) String() string {
	text := newClassText("SalesTariffType")
	text.add("id", s.id.String())
	addOptional(text, "salesTariffDescription", s.salesTariffDescription)
	addOptional(text, "numEPriceLevels", s.numEPriceLevels)
	text.list(salesTariffEntryField, len(s.salesTariffEntry))
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SalesTariffType] meets the rules of section
// 2.40. It returns nil for every value from [NewSalesTariffType]. For the
// zero value SalesTariffType{}, it returns the *ValidationError of
// salesTariffEntry, which wraps [ErrEmptyValue]. validate never panics.
func (s SalesTariffType) validate() error {
	return itemRange(
		salesTariffEntryField,
		"SalesTariffEntryType",
		salesTariffEntryRule,
		"Datatypes 2.40",
		len(s.salesTariffEntry),
		maxScheduleItems,
	)
}
