package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ComponentType)(nil)

// ComponentTypeFields holds the validated fields of a [ComponentType]
// (section 2.16). Build each field with its own constructor;
// [NewComponentType] checks them.
type ComponentTypeFields struct {
	// Name is name, identifierString[0..50], 1..1. Spec: "Required. Name of
	// the component. Name should be taken from the list of standardized
	// component names whenever possible. Case Insensitive. strongly advised
	// to use Camel Case."
	Name IdentifierString50
	// Instance is instance, identifierString[0..50], 0..1. Spec: "Optional.
	// Name of instance in case the component exists as multiple instances.
	// Case Insensitive. strongly advised to use Camel Case." Set it to nil
	// to leave the field absent.
	Instance *IdentifierString50
	// Evse is evse, [EVSEType], 0..1 (section 2.23). Spec: "Optional.
	// Specifies the EVSE when component is located at EVSE level, also
	// specifies the connector when component is located at Connector
	// level." Set it to nil to leave the field absent.
	Evse *EVSEType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ComponentType is the OCPP 2.0.1 class ComponentType: "A physical or
// logical component"
//
// Fields: name (identifierString[0..50], 1..1), instance
// (identifierString[0..50], 0..1), evse ([EVSEType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The spec advises standardized names and Camel Case ("should", "strongly
// advised"); those are advice, not rules, so they are not checked.
//
// Do not compare two ComponentType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one, with Equal
// for name and instance, which are case-insensitive.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.16
// ComponentType.
type ComponentType struct {
	name       IdentifierString50
	instance   *IdentifierString50
	evse       *EVSEType
	customData *CustomDataType
}

// NewComponentType creates a new [ComponentType] from validated fields.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if:
//   - Evse is set and its id is 0 or less, as in the zero value EVSEType{}
//     (section 2.23). The Field of the error is "evse.id". Build Evse with
//     [NewEVSEType].
func NewComponentType(fields ComponentTypeFields) (ComponentType, error) {
	if fields.Evse != nil {
		err := fields.Evse.validate()
		if err != nil {
			return ComponentType{}, inField("evse", err)
		}
	}

	return ComponentType{
		name:       fields.Name,
		instance:   copyPointer(fields.Instance),
		evse:       copyPointer(fields.Evse),
		customData: copyPointer(fields.CustomData),
	}, nil
}

// Name returns name (section 2.16).
func (c ComponentType) Name() IdentifierString50 {
	return c.name
}

// Instance returns a copy of instance (section 2.16), or nil if the field is
// absent.
func (c ComponentType) Instance() *IdentifierString50 {
	return copyPointer(c.instance)
}

// Evse returns a copy of evse (section 2.16), or nil if the field is absent.
func (c ComponentType) Evse() *EVSEType {
	return copyPointer(c.evse)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ComponentType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ComponentType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	ComponentType{name: Connector, evse: EVSEType{id: 1, connectorId: 2}}
//
// The format may change between releases; do not parse it.
func (c ComponentType) String() string {
	text := newClassText("ComponentType")
	text.add("name", c.name.String())
	addOptional(text, "instance", c.instance)
	addOptional(text, "evse", c.evse)
	addOptional(text, "customData", c.customData)

	return text.String()
}
