package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = InstallCertificateStatusEnumType("")

// InstallCertificateStatusEnumType is the OCPP 2.0.1 enumeration
// InstallCertificateStatusEnumType.
//
// Part 2 says that InstallCertificateStatusEnumType is used by:
// installCertificate:InstallCertificateResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.44
// InstallCertificateStatusEnumType.
type InstallCertificateStatusEnumType string

// [InstallCertificateStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.44.
const (
	// InstallCertificateStatusEnumTypeAccepted is "Accepted": "The
	// installation of the certificate succeeded."
	InstallCertificateStatusEnumTypeAccepted InstallCertificateStatusEnumType = "Accepted"
	// InstallCertificateStatusEnumTypeRejected is "Rejected": "The
	// certificate is invalid and/or incorrect OR the CSO tries to install
	// more certificates than allowed."
	InstallCertificateStatusEnumTypeRejected InstallCertificateStatusEnumType = "Rejected"
	// InstallCertificateStatusEnumTypeFailed is "Failed": "The certificate is
	// valid and correct, but there is another reason the installation did not
	// succeed."
	InstallCertificateStatusEnumTypeFailed InstallCertificateStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the
// [InstallCertificateStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.44.
func (i InstallCertificateStatusEnumType) IsValid() bool {
	switch i {
	case InstallCertificateStatusEnumTypeAccepted,
		InstallCertificateStatusEnumTypeRejected,
		InstallCertificateStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i InstallCertificateStatusEnumType) String() string {
	return string(i)
}

// ParseInstallCertificateStatusEnumType returns the
// [InstallCertificateStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.44. The match is
// case-sensitive and input is not trimmed. For example,
// ParseInstallCertificateStatusEnumType("Accepted") returns
// InstallCertificateStatusEnumTypeAccepted, but
// ParseInstallCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     InstallCertificateStatusEnumType values of section 3.44.
func ParseInstallCertificateStatusEnumType(
	input string,
) (InstallCertificateStatusEnumType, error) {
	return parseEnum[InstallCertificateStatusEnumType](
		input,
		"InstallCertificateStatusEnumType",
		"Enumerations 3.44",
	)
}
