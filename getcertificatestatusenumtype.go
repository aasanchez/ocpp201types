package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetCertificateStatusEnumType("")

// GetCertificateStatusEnumType is the OCPP 2.0.1 enumeration
// GetCertificateStatusEnumType.
//
// Part 2 says that GetCertificateStatusEnumType is used by:
// getCertificateStatus:GetCertificateStatusResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.37
// GetCertificateStatusEnumType.
type GetCertificateStatusEnumType string

// [GetCertificateStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.37.
const (
	// GetCertificateStatusEnumTypeAccepted is "Accepted": "Successfully
	// retrieved the OCSP certificate status."
	GetCertificateStatusEnumTypeAccepted GetCertificateStatusEnumType = "Accepted"
	// GetCertificateStatusEnumTypeFailed is "Failed": "Failed to retrieve the
	// OCSP certificate status."
	GetCertificateStatusEnumTypeFailed GetCertificateStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the
// [GetCertificateStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.37.
func (g GetCertificateStatusEnumType) IsValid() bool {
	switch g {
	case GetCertificateStatusEnumTypeAccepted,
		GetCertificateStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetCertificateStatusEnumType) String() string {
	return string(g)
}

// ParseGetCertificateStatusEnumType returns the
// [GetCertificateStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.37. The match is
// case-sensitive and input is not trimmed. For example,
// ParseGetCertificateStatusEnumType("Accepted") returns
// GetCertificateStatusEnumTypeAccepted, but
// ParseGetCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetCertificateStatusEnumType values of section 3.37.
func ParseGetCertificateStatusEnumType(
	input string,
) (GetCertificateStatusEnumType, error) {
	return parseEnum[GetCertificateStatusEnumType](
		input,
		"GetCertificateStatusEnumType",
		"Enumerations 3.37",
	)
}
