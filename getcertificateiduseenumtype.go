package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetCertificateIdUseEnumType("")

// GetCertificateIdUseEnumType is the OCPP 2.0.1 enumeration
// GetCertificateIdUseEnumType.
//
// Part 2 says that GetCertificateIdUseEnumType is used by:
// Common:CertificateHashDataChainType,
// getInstalledCertificateIds:GetInstalledCertificateIdsRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.36
// GetCertificateIdUseEnumType.
type GetCertificateIdUseEnumType string

// [GetCertificateIdUseEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.36.
const (
	// GetCertificateIdUseEnumTypeV2GRootCertificate is "V2GRootCertificate":
	// "Use for certificate of the V2G Root."
	GetCertificateIdUseEnumTypeV2GRootCertificate GetCertificateIdUseEnumType = "V2GRootCertificate"
	// GetCertificateIdUseEnumTypeMORootCertificate is "MORootCertificate":
	// "Use for certificate from an eMobility Service provider. To support PnC
	// charging with contracts from service providers that not derived their
	// certificates from the V2G root."
	GetCertificateIdUseEnumTypeMORootCertificate GetCertificateIdUseEnumType = "MORootCertificate"
	// GetCertificateIdUseEnumTypeCSMSRootCertificate is
	// "CSMSRootCertificate": "Root certificate for verification of the CSMS
	// certificate."
	GetCertificateIdUseEnumTypeCSMSRootCertificate GetCertificateIdUseEnumType = "CSMSRootCertificate"
	// GetCertificateIdUseEnumTypeV2GCertificateChain is
	// "V2GCertificateChain": "ISO 15118 V2G certificate chain (excluding the
	// V2GRootCertificate)."
	GetCertificateIdUseEnumTypeV2GCertificateChain GetCertificateIdUseEnumType = "V2GCertificateChain"
	// GetCertificateIdUseEnumTypeManufacturerRootCertificate is
	// "ManufacturerRootCertificate": "Root certificate for verification of
	// the Manufacturer certificate."
	GetCertificateIdUseEnumTypeManufacturerRootCertificate GetCertificateIdUseEnumType = "ManufacturerRootCertificate"
)

// IsValid reports whether the value is one of the
// [GetCertificateIdUseEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.36.
func (g GetCertificateIdUseEnumType) IsValid() bool {
	switch g {
	case GetCertificateIdUseEnumTypeV2GRootCertificate,
		GetCertificateIdUseEnumTypeMORootCertificate,
		GetCertificateIdUseEnumTypeCSMSRootCertificate,
		GetCertificateIdUseEnumTypeV2GCertificateChain,
		GetCertificateIdUseEnumTypeManufacturerRootCertificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetCertificateIdUseEnumType) String() string {
	return string(g)
}

// ParseGetCertificateIdUseEnumType returns the [GetCertificateIdUseEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.36. The match is case-sensitive and input is not
// trimmed. For example,
// ParseGetCertificateIdUseEnumType("V2GRootCertificate") returns
// GetCertificateIdUseEnumTypeV2GRootCertificate, but
// ParseGetCertificateIdUseEnumType("v2grootcertificate") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetCertificateIdUseEnumType values of section 3.36.
func ParseGetCertificateIdUseEnumType(
	input string,
) (GetCertificateIdUseEnumType, error) {
	return parseEnum[GetCertificateIdUseEnumType](
		input,
		"GetCertificateIdUseEnumType",
		"Enumerations 3.36",
	)
}
