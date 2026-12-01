package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Iso15118EVCertificateStatusEnumType("")

// Iso15118EVCertificateStatusEnumType is the OCPP 2.0.1 enumeration
// Iso15118EVCertificateStatusEnumType.
//
// Part 2 says that Iso15118EVCertificateStatusEnumType is used by:
// get15118EVCertificate:Get15118EVCertificateResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.46
// Iso15118EVCertificateStatusEnumType.
type Iso15118EVCertificateStatusEnumType string

// [Iso15118EVCertificateStatusEnumType] values, as defined in OCPP 2.0.1
// Edition 4, Part 2, Enumerations, section 3.46.
const (
	// Iso15118EVCertificateStatusEnumTypeAccepted is "Accepted": "exiResponse
	// included. This is no indication whether the update was successful, just
	// that the message was processed properly."
	Iso15118EVCertificateStatusEnumTypeAccepted Iso15118EVCertificateStatusEnumType = "Accepted"
	// Iso15118EVCertificateStatusEnumTypeFailed is "Failed": "Processing of
	// the message was not successful, no exiResponse included."
	Iso15118EVCertificateStatusEnumTypeFailed Iso15118EVCertificateStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the
// [Iso15118EVCertificateStatusEnumType] values in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.46.
func (i Iso15118EVCertificateStatusEnumType) IsValid() bool {
	switch i {
	case Iso15118EVCertificateStatusEnumTypeAccepted,
		Iso15118EVCertificateStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i Iso15118EVCertificateStatusEnumType) String() string {
	return string(i)
}

// ParseIso15118EVCertificateStatusEnumType returns the
// [Iso15118EVCertificateStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.46. The
// match is case-sensitive and input is not trimmed. For example,
// ParseIso15118EVCertificateStatusEnumType("Accepted") returns
// Iso15118EVCertificateStatusEnumTypeAccepted, but
// ParseIso15118EVCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     Iso15118EVCertificateStatusEnumType values of section 3.46.
func ParseIso15118EVCertificateStatusEnumType(
	input string,
) (Iso15118EVCertificateStatusEnumType, error) {
	return parseEnum[Iso15118EVCertificateStatusEnumType](
		input,
		"Iso15118EVCertificateStatusEnumType",
		"Enumerations 3.46",
	)
}
