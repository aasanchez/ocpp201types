package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateActionEnumType("")

// CertificateActionEnumType is the OCPP 2.0.1 enumeration
// CertificateActionEnumType.
//
// Part 2 says that CertificateActionEnumType is used by:
// get15118EVCertificate:Get15118EVCertificateRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.7
// CertificateActionEnumType.
type CertificateActionEnumType string

// [CertificateActionEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.7.
const (
	// CertificateActionEnumTypeInstall is "Install": "Install the provided
	// certificate."
	CertificateActionEnumTypeInstall CertificateActionEnumType = "Install"
	// CertificateActionEnumTypeUpdate is "Update": "Update the provided
	// certificate."
	CertificateActionEnumTypeUpdate CertificateActionEnumType = "Update"
)

// IsValid reports whether the value is one of the [CertificateActionEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.7.
func (c CertificateActionEnumType) IsValid() bool {
	switch c {
	case CertificateActionEnumTypeInstall,
		CertificateActionEnumTypeUpdate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateActionEnumType) String() string {
	return string(c)
}

// ParseCertificateActionEnumType returns the [CertificateActionEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.7. The match is case-sensitive and input is not
// trimmed. For example, ParseCertificateActionEnumType("Install") returns
// CertificateActionEnumTypeInstall, but
// ParseCertificateActionEnumType("install") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateActionEnumType values of section 3.7.
func ParseCertificateActionEnumType(
	input string,
) (CertificateActionEnumType, error) {
	return parseEnum[CertificateActionEnumType](
		input,
		"CertificateActionEnumType",
		"Enumerations 3.7",
	)
}
