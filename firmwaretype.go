package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*FirmwareType)(nil)

// FirmwareTypeFields holds the validated fields of a [FirmwareType]
// (section 2.24). Build each field with its own constructor;
// [NewFirmwareType] checks them.
type FirmwareTypeFields struct {
	// Location is location, string[0..512], 1..1. Spec: "Required. URI
	// defining the origin of the firmware."
	Location String512
	// RetrieveDateTime is retrieveDateTime, dateTime, 1..1. Spec:
	// "Required. Date and time at which the firmware shall be retrieved."
	RetrieveDateTime DateTime
	// InstallDateTime is installDateTime, dateTime, 0..1. Spec: "Optional.
	// Date and time at which the firmware shall be installed." Set it to
	// nil to leave the field absent.
	InstallDateTime *DateTime
	// SigningCertificate is signingCertificate, string[0..5500], 0..1.
	// Spec: "Optional. Certificate with which the firmware was signed. PEM
	// encoded X.509 certificate." Set it to nil to leave the field absent.
	SigningCertificate *String5500
	// Signature is signature, string[0..800], 0..1. Spec: "Optional. Base64
	// encoded firmware signature." Set it to nil to leave the field absent.
	Signature *String800
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FirmwareType is the OCPP 2.0.1 class FirmwareType: "Represents a copy of
// the firmware that can be loaded/updated on the Charging Station." It is
// used by UpdateFirmwareRequest.
//
// Fields: location (string[0..512], 1..1), retrieveDateTime (dateTime,
// 1..1), installDateTime (dateTime, 0..1), signingCertificate
// (string[0..5500], 0..1), signature (string[0..800], 0..1) and customData
// ([CustomDataType], 0..1).
//
// Not checked, because section 2.24 describes the values but states no
// rule for them: the URI form of location, the PEM form of
// signingCertificate and the Base64 form of signature.
//
// Do not compare two FirmwareType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.24
// FirmwareType.
type FirmwareType struct {
	location           String512
	retrieveDateTime   DateTime
	installDateTime    *DateTime
	signingCertificate *String5500
	signature          *String800
	customData         *CustomDataType
}

// NewFirmwareType creates a new [FirmwareType] from validated fields
// (section 2.24). It cannot fail: section 2.24 states no rule beyond the
// field types.
func NewFirmwareType(fields FirmwareTypeFields) FirmwareType {
	return FirmwareType{
		location:           fields.Location,
		retrieveDateTime:   fields.RetrieveDateTime,
		installDateTime:    copyPointer(fields.InstallDateTime),
		signingCertificate: copyPointer(fields.SigningCertificate),
		signature:          copyPointer(fields.Signature),
		customData:         copyPointer(fields.CustomData),
	}
}

// Location returns location (section 2.24).
func (f FirmwareType) Location() String512 {
	return f.location
}

// RetrieveDateTime returns retrieveDateTime (section 2.24).
func (f FirmwareType) RetrieveDateTime() DateTime {
	return f.retrieveDateTime
}

// InstallDateTime returns a copy of installDateTime (section 2.24), or nil
// if the field is absent.
func (f FirmwareType) InstallDateTime() *DateTime {
	return copyPointer(f.installDateTime)
}

// SigningCertificate returns a copy of signingCertificate (section 2.24),
// or nil if the field is absent.
func (f FirmwareType) SigningCertificate() *String5500 {
	return copyPointer(f.signingCertificate)
}

// Signature returns a copy of signature (section 2.24), or nil if the
// field is absent.
func (f FirmwareType) Signature() *String800 {
	return copyPointer(f.signature)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FirmwareType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FirmwareType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. It
// writes signingCertificate and signature only by their length. For
// example:
//
//	FirmwareType{location: https://example.com/fw.bin,
//	retrieveDateTime: 2026-01-02T03:04:05Z, signature: [88 bytes]}
//
// The format may change between releases; do not parse it.
func (f FirmwareType) String() string {
	text := newClassText("FirmwareType")
	text.add("location", f.location.String())
	text.add("retrieveDateTime", f.retrieveDateTime.String())
	addOptional(text, "installDateTime", f.installDateTime)

	if f.signingCertificate != nil {
		text.size("signingCertificate", f.signingCertificate.Value())
	}

	if f.signature != nil {
		text.size("signature", f.signature.Value())
	}

	addOptional(text, "customData", f.customData)

	return text.String()
}
