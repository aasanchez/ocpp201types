package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DeleteCertificateStatusEnumType("")

// DeleteCertificateStatusEnumType is the OCPP 2.0.1 enumeration
// DeleteCertificateStatusEnumType.
//
// Part 2 says that DeleteCertificateStatusEnumType is used by:
// deleteCertificate:DeleteCertificateResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.28
// DeleteCertificateStatusEnumType.
type DeleteCertificateStatusEnumType string

// [DeleteCertificateStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.28.
const (
	// DeleteCertificateStatusEnumTypeAccepted is "Accepted": "Normal
	// successful completion (no errors)."
	DeleteCertificateStatusEnumTypeAccepted DeleteCertificateStatusEnumType = "Accepted"
	// DeleteCertificateStatusEnumTypeFailed is "Failed": "The Charging
	// Station either failed to remove the certificate or rejected the
	// request. A Charging Station may reject the request to prevent the
	// deletion of a certificate, if it is the last one from its certificate
	// type."
	DeleteCertificateStatusEnumTypeFailed DeleteCertificateStatusEnumType = "Failed"
	// DeleteCertificateStatusEnumTypeNotFound is "NotFound": "Requested
	// resource not found."
	DeleteCertificateStatusEnumTypeNotFound DeleteCertificateStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the
// [DeleteCertificateStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.28.
func (d DeleteCertificateStatusEnumType) IsValid() bool {
	switch d {
	case DeleteCertificateStatusEnumTypeAccepted,
		DeleteCertificateStatusEnumTypeFailed,
		DeleteCertificateStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DeleteCertificateStatusEnumType) String() string {
	return string(d)
}

// ParseDeleteCertificateStatusEnumType returns the
// [DeleteCertificateStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.28. The match is
// case-sensitive and input is not trimmed. For example,
// ParseDeleteCertificateStatusEnumType("Accepted") returns
// DeleteCertificateStatusEnumTypeAccepted, but
// ParseDeleteCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DeleteCertificateStatusEnumType values of section 3.28.
func ParseDeleteCertificateStatusEnumType(
	input string,
) (DeleteCertificateStatusEnumType, error) {
	return parseEnum[DeleteCertificateStatusEnumType](
		input,
		"DeleteCertificateStatusEnumType",
		"Enumerations 3.28",
	)
}
