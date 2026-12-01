package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingStationType)(nil)

// ChargingStationTypeFields holds the validated fields of a
// [ChargingStationType] (section 2.13). Build each field with its own
// constructor.
type ChargingStationTypeFields struct {
	// SerialNumber is serialNumber, string[0..25], 0..1. Spec: "Optional.
	// Vendor-specific device identifier." Set it to nil to leave the field
	// absent.
	SerialNumber *String25
	// Model is model, string[0..20], 1..1. Spec: "Required. Defines the
	// model of the device."
	Model String20
	// VendorName is vendorName, string[0..50], 1..1. Spec: "Required.
	// Identifies the vendor (not necessarily in a unique manner)."
	VendorName String50
	// FirmwareVersion is firmwareVersion, string[0..50], 0..1. Spec:
	// "Optional. This contains the firmware version of the Charging
	// Station." Set it to nil to leave the field absent.
	FirmwareVersion *String50
	// Modem is modem, [ModemType], 0..1 (section 2.33). Spec: "Optional.
	// Defines the functional parameters of a communication link." Set it to
	// nil to leave the field absent.
	Modem *ModemType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingStationType is the OCPP 2.0.1 class ChargingStationType: "The
// physical system where an Electrical Vehicle (EV) can be charged."
//
// Fields: serialNumber (string[0..25], 0..1), model (string[0..20], 1..1),
// vendorName (string[0..50], 1..1), firmwareVersion (string[0..50], 0..1),
// modem ([ModemType], 0..1) and customData ([CustomDataType], 0..1).
//
// Section 2.13 states no rule beyond the field types, so every
// ChargingStationType, including the zero value ChargingStationType{}, is
// valid. Do not compare two ChargingStationType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.13
// ChargingStationType.
type ChargingStationType struct {
	serialNumber    *String25
	model           String20
	vendorName      String50
	firmwareVersion *String50
	modem           *ModemType
	customData      *CustomDataType
}

// NewChargingStationType creates a new [ChargingStationType] from validated
// fields (section 2.13). It cannot fail: section 2.13 states no rule beyond
// the field types, which the field constructors check.
func NewChargingStationType(
	fields ChargingStationTypeFields,
) ChargingStationType {
	return ChargingStationType{
		serialNumber:    copyPointer(fields.SerialNumber),
		model:           fields.Model,
		vendorName:      fields.VendorName,
		firmwareVersion: copyPointer(fields.FirmwareVersion),
		modem:           copyPointer(fields.Modem),
		customData:      copyPointer(fields.CustomData),
	}
}

// SerialNumber returns a copy of serialNumber (section 2.13), or nil if the
// field is absent.
func (c ChargingStationType) SerialNumber() *String25 {
	return copyPointer(c.serialNumber)
}

// Model returns model (section 2.13).
func (c ChargingStationType) Model() String20 {
	return c.model
}

// VendorName returns vendorName (section 2.13).
func (c ChargingStationType) VendorName() String50 {
	return c.vendorName
}

// FirmwareVersion returns a copy of firmwareVersion (section 2.13), or nil
// if the field is absent.
func (c ChargingStationType) FirmwareVersion() *String50 {
	return copyPointer(c.firmwareVersion)
}

// Modem returns a copy of modem (section 2.13), or nil if the field is
// absent.
func (c ChargingStationType) Modem() *ModemType {
	return copyPointer(c.modem)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingStationType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingStationType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ChargingStationType{model: AC-22, vendorName: Example}
//
// The format may change between releases; do not parse it.
func (c ChargingStationType) String() string {
	text := newClassText("ChargingStationType")
	addOptional(text, "serialNumber", c.serialNumber)
	text.add("model", c.model.String())
	text.add("vendorName", c.vendorName.String())
	addOptional(text, "firmwareVersion", c.firmwareVersion)
	addOptional(text, "modem", c.modem)
	addOptional(text, "customData", c.customData)

	return text.String()
}
