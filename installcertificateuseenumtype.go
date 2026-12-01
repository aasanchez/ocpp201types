package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = InstallCertificateUseEnumType("")

// InstallCertificateUseEnumType is the OCPP 2.0.1 enumeration
// InstallCertificateUseEnumType.
//
// Part 2 says that InstallCertificateUseEnumType is used by:
// installCertificate:InstallCertificateRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.45
// InstallCertificateUseEnumType.
type InstallCertificateUseEnumType string

// [InstallCertificateUseEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.45.
const (
	// InstallCertificateUseEnumTypeV2GRootCertificate is
	// "V2GRootCertificate": "Use for certificate of the V2G Root, a V2G
	// Charging Station Certificate MUST be derived from one of the installed
	// V2GRootCertificate certificates."
	InstallCertificateUseEnumTypeV2GRootCertificate InstallCertificateUseEnumType = "V2GRootCertificate"
	// InstallCertificateUseEnumTypeMORootCertificate is "MORootCertificate":
	// "Use for certificate from an eMobility Service provider. To support PnC
	// charging with contracts from service providers that not derived their
	// certificates from the V2G root."
	InstallCertificateUseEnumTypeMORootCertificate InstallCertificateUseEnumType = "MORootCertificate"
	// InstallCertificateUseEnumTypeCSMSRootCertificate is
	// "CSMSRootCertificate": "Root certificate, used by the CA to sign the
	// CSMS and Charging Station certificate."
	InstallCertificateUseEnumTypeCSMSRootCertificate InstallCertificateUseEnumType = "CSMSRootCertificate"
	// InstallCertificateUseEnumTypeManufacturerRootCertificate is
	// "ManufacturerRootCertificate": "Root certificate for verification of
	// the Manufacturer certificate."
	InstallCertificateUseEnumTypeManufacturerRootCertificate InstallCertificateUseEnumType = "ManufacturerRootCertificate"
)

// IsValid reports whether the value is one of the
// [InstallCertificateUseEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.45.
func (i InstallCertificateUseEnumType) IsValid() bool {
	switch i {
	case InstallCertificateUseEnumTypeV2GRootCertificate,
		InstallCertificateUseEnumTypeMORootCertificate,
		InstallCertificateUseEnumTypeCSMSRootCertificate,
		InstallCertificateUseEnumTypeManufacturerRootCertificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i InstallCertificateUseEnumType) String() string {
	return string(i)
}

// ParseInstallCertificateUseEnumType returns the
// [InstallCertificateUseEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.45. The match is
// case-sensitive and input is not trimmed. For example,
// ParseInstallCertificateUseEnumType("V2GRootCertificate") returns
// InstallCertificateUseEnumTypeV2GRootCertificate, but
// ParseInstallCertificateUseEnumType("v2grootcertificate") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     InstallCertificateUseEnumType values of section 3.45.
func ParseInstallCertificateUseEnumType(
	input string,
) (InstallCertificateUseEnumType, error) {
	return parseEnum[InstallCertificateUseEnumType](
		input,
		"InstallCertificateUseEnumType",
		"Enumerations 3.45",
	)
}
