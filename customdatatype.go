package ocpp201types

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CustomDataType)(nil)

// CustomDataTypeFields holds the fields of a [CustomDataType] (DataTransfer,
// section 1, and the Part 3 JSON schemas). Build each
// field with its own constructor; [NewCustomDataType] copies them.
type CustomDataTypeFields struct {
	// VendorId is vendorId, string[0..255], 1..1 in the JSON schema
	// definition CustomDataType.
	VendorId String255
	// Properties are the custom properties that the vendor adds next to
	// vendorId, by property name. Each value is the JSON text of the
	// property, as received. The package does not read or check it: the
	// OCPP-J library encodes and decodes JSON. Set it to nil when there are
	// none.
	Properties map[string]json.RawMessage
}

// CustomDataType is the class that every OCPP 2.0.1 class can hold in its
// optional customData field, to carry vendor-specific data. Part 2 says: "A
// CustomData element exists as an optional element in the JSON schemas of
// all types. CustomData is the only class in the JSON schema files that
// allows additional properties. It can thus be used to add additional custom
// attributes to any type. The CustomData has been deliberately left out of
// the specification document, because it would introduce a lot of clutter
// and it is not meant to be used in standard implementations."
//
// Part 2 has no table for CustomDataType. Its fields come from the JSON
// schemas of Part 3: vendorId (string[0..255], 1..1) and any other property.
//
// CustomDataType holds a map, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, DataTransfer, section 1 Introduction,
// and the JSON schema definition CustomDataType of Part 3.
type CustomDataType struct {
	vendorId   String255
	properties map[string]json.RawMessage
}

// NewCustomDataType creates a new [CustomDataType] from fields. It cannot
// fail: the spec (DataTransfer, section 1) states no rule for
// CustomDataType, and [NewString255]
// checks vendorId. It copies Properties, so a later change to the map or to
// its values does not change the CustomDataType.
func NewCustomDataType(fields CustomDataTypeFields) CustomDataType {
	return CustomDataType{
		vendorId:   fields.VendorId,
		properties: copyProperties(fields.Properties),
	}
}

// copyProperties returns a deep copy of properties, or nil when it is
// empty.
func copyProperties(
	properties map[string]json.RawMessage,
) map[string]json.RawMessage {
	if len(properties) == noLength {
		return nil
	}

	copied := maps.Clone(properties)
	for name, value := range copied {
		copied[name] = bytes.Clone(value)
	}

	return copied
}

// VendorId returns vendorId (Part 3, JSON schema).
func (c CustomDataType) VendorId() String255 {
	return c.vendorId
}

// Properties returns a copy of properties (Part 3, JSON schema): the custom
// properties by property name, or nil when there are none. Each value is
// the JSON text of the property.
func (c CustomDataType) Properties() map[string]json.RawMessage {
	return copyProperties(c.properties)
}

// String returns a text form of the [CustomDataType] for debugging. It
// shows the properties only by their number, for example:
//
//	CustomDataType{vendorId: com.example, properties: [2 items]}
//
// The format may change between releases; do not parse it.
func (c CustomDataType) String() string {
	text := newClassText("CustomDataType")
	text.add("vendorId", c.vendorId.String())
	text.list("properties", len(c.properties))

	return text.String()
}
