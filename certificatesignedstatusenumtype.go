package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateSignedStatusEnumType("")

// CertificateSignedStatusEnumType is the OCPP 2.0.1 enumeration
// CertificateSignedStatusEnumType.
//
// Part 2 says that CertificateSignedStatusEnumType is used by:
// certificateSigned:CertificateSignedResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.8
// CertificateSignedStatusEnumType.
type CertificateSignedStatusEnumType string

// [CertificateSignedStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.8.
const (
	// CertificateSignedStatusEnumTypeAccepted is "Accepted": "Signed
	// certificate is valid."
	CertificateSignedStatusEnumTypeAccepted CertificateSignedStatusEnumType = "Accepted"
	// CertificateSignedStatusEnumTypeRejected is "Rejected": "Signed
	// certificate is invalid."
	CertificateSignedStatusEnumTypeRejected CertificateSignedStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [CertificateSignedStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.8.
func (c CertificateSignedStatusEnumType) IsValid() bool {
	switch c {
	case CertificateSignedStatusEnumTypeAccepted,
		CertificateSignedStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateSignedStatusEnumType) String() string {
	return string(c)
}

// ParseCertificateSignedStatusEnumType returns the
// [CertificateSignedStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.8. The match is
// case-sensitive and input is not trimmed. For example,
// ParseCertificateSignedStatusEnumType("Accepted") returns
// CertificateSignedStatusEnumTypeAccepted, but
// ParseCertificateSignedStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateSignedStatusEnumType values of section 3.8.
func ParseCertificateSignedStatusEnumType(
	input string,
) (CertificateSignedStatusEnumType, error) {
	return parseEnum[CertificateSignedStatusEnumType](
		input,
		"CertificateSignedStatusEnumType",
		"Enumerations 3.8",
	)
}
