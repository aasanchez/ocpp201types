package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EVSEType)(nil)

const (
	// evseSection is the section of Part 2 that defines EVSEType.
	evseSection = "Datatypes 2.23"
	// evseIdRule is the description of id in section 2.23. It states the
	// rule that id is greater than 0.
	evseIdRule = "Required. EVSE Identifier. This contains a number (> 0) " +
		"designating an EVSE of the Charging Station."
	// minEvseId is the smallest id that evseIdRule allows.
	minEvseId = 1
)

// EVSETypeFields holds the validated fields of an [EVSEType] (section 2.23).
// Build each field with its own constructor; [NewEVSEType] checks them.
type EVSETypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. EVSE Identifier. This
	// contains a number (> 0) designating an EVSE of the Charging Station."
	Id Integer
	// ConnectorId is connectorId, integer, 0..1. Spec: "Optional. An id to
	// designate a specific connector (on an EVSE) by connector index
	// number." Set it to nil to leave the field absent.
	ConnectorId *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVSEType is the OCPP 2.0.1 class EVSEType: "Electric Vehicle Supply
// Equipment"
//
// Fields: id (integer, 1..1), connectorId (integer, 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value EVSEType{} is not valid: its id is 0, and section 2.23
// requires a number greater than 0.
//
// Do not compare two EVSEType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.23 EVSEType.
type EVSEType struct {
	id          Integer
	connectorId *Integer
	customData  *CustomDataType
}

// NewEVSEType creates a new [EVSEType] from validated fields.
//
// It returns a [*ValidationError] for the field "id" that wraps
// [ErrInvalidValue] if:
//   - Id is 0 or less. Section 2.23: "This contains a number (> 0)
//     designating an EVSE of the Charging Station."
//
// Not checked, because section 2.23 states no rule for it: the range of
// ConnectorId.
func NewEVSEType(fields EVSETypeFields) (EVSEType, error) {
	evse := EVSEType{
		id:          fields.Id,
		connectorId: copyPointer(fields.ConnectorId),
		customData:  copyPointer(fields.CustomData),
	}

	err := evse.validate()
	if err != nil {
		return EVSEType{}, err
	}

	return evse, nil
}

// Id returns id (section 2.23), a number greater than 0.
func (e EVSEType) Id() Integer {
	return e.id
}

// ConnectorId returns a copy of connectorId (section 2.23), or nil if the
// field is absent.
func (e EVSEType) ConnectorId() *Integer {
	return copyPointer(e.connectorId)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVSEType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVSEType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	EVSEType{id: 1, connectorId: 2}
//
// The format may change between releases; do not parse it.
func (e EVSEType) String() string {
	text := newClassText("EVSEType")
	text.add("id", e.id.String())
	addOptional(text, "connectorId", e.connectorId)
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVSEType] meets the rules of section 2.23.
// It returns nil for every value from [NewEVSEType]. For the zero value
// EVSEType{}, whose id is 0, it returns the *ValidationError of id. A
// constructor that takes an EVSEType calls validate to reject the zero
// value. validate never panics.
func (e EVSEType) validate() error {
	if e.id.Value() < minEvseId {
		return invalidValue(
			"id",
			integerType,
			e.id.String(),
			evseIdRule,
			evseSection,
		)
	}

	return nil
}
