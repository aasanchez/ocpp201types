package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AuthorizeCertificateStatusEnumType("")

// AuthorizeCertificateStatusEnumType is the OCPP 2.0.1 enumeration
// AuthorizeCertificateStatusEnumType: "Status of the EV Contract
// certificate."
//
// Part 2 says that AuthorizeCertificateStatusEnumType is used by:
// authorize:AuthorizeResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.4
// AuthorizeCertificateStatusEnumType.
type AuthorizeCertificateStatusEnumType string

// [AuthorizeCertificateStatusEnumType] values, as defined in OCPP 2.0.1
// Edition 4, Part 2, Enumerations, section 3.4.
const (
	// AuthorizeCertificateStatusEnumTypeAccepted is "Accepted": "Positive
	// response"
	AuthorizeCertificateStatusEnumTypeAccepted AuthorizeCertificateStatusEnumType = "Accepted"
	// AuthorizeCertificateStatusEnumTypeSignatureError is "SignatureError":
	// "<not used>"
	AuthorizeCertificateStatusEnumTypeSignatureError AuthorizeCertificateStatusEnumType = "SignatureError"
	// AuthorizeCertificateStatusEnumTypeCertificateExpired is
	// "CertificateExpired": "If the contract certificate in the
	// AuthorizeRequest is expired."
	AuthorizeCertificateStatusEnumTypeCertificateExpired AuthorizeCertificateStatusEnumType = "CertificateExpired"
	// AuthorizeCertificateStatusEnumTypeCertificateRevoked is
	// "CertificateRevoked": "If the Charging Station or CSMS determine (via a
	// CRL or OCSP response) that the contract certificate in the
	// AuthorizeRequest is marked as revoked."
	AuthorizeCertificateStatusEnumTypeCertificateRevoked AuthorizeCertificateStatusEnumType = "CertificateRevoked"
	// AuthorizeCertificateStatusEnumTypeNoCertificateAvailable is
	// "NoCertificateAvailable": "<not used>"
	AuthorizeCertificateStatusEnumTypeNoCertificateAvailable AuthorizeCertificateStatusEnumType = "NoCertificateAvailable"
	// AuthorizeCertificateStatusEnumTypeCertChainError is "CertChainError":
	// "If the contract certificate contained in the AuthorizeRequest message
	// is not valid."
	AuthorizeCertificateStatusEnumTypeCertChainError AuthorizeCertificateStatusEnumType = "CertChainError"
	// AuthorizeCertificateStatusEnumTypeContractCancelled is
	// "ContractCancelled": "If the EMAID provided by EVCC is invalid,
	// unknown, expired or blocked."
	AuthorizeCertificateStatusEnumTypeContractCancelled AuthorizeCertificateStatusEnumType = "ContractCancelled"
)

// IsValid reports whether the value is one of the
// [AuthorizeCertificateStatusEnumType] values in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.4.
func (a AuthorizeCertificateStatusEnumType) IsValid() bool {
	switch a {
	case AuthorizeCertificateStatusEnumTypeAccepted,
		AuthorizeCertificateStatusEnumTypeSignatureError,
		AuthorizeCertificateStatusEnumTypeCertificateExpired,
		AuthorizeCertificateStatusEnumTypeCertificateRevoked,
		AuthorizeCertificateStatusEnumTypeNoCertificateAvailable,
		AuthorizeCertificateStatusEnumTypeCertChainError,
		AuthorizeCertificateStatusEnumTypeContractCancelled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AuthorizeCertificateStatusEnumType) String() string {
	return string(a)
}

// ParseAuthorizeCertificateStatusEnumType returns the
// [AuthorizeCertificateStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.4. The
// match is case-sensitive and input is not trimmed. For example,
// ParseAuthorizeCertificateStatusEnumType("Accepted") returns
// AuthorizeCertificateStatusEnumTypeAccepted, but
// ParseAuthorizeCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AuthorizeCertificateStatusEnumType values of section 3.4.
func ParseAuthorizeCertificateStatusEnumType(
	input string,
) (AuthorizeCertificateStatusEnumType, error) {
	return parseEnum[AuthorizeCertificateStatusEnumType](
		input,
		"AuthorizeCertificateStatusEnumType",
		"Enumerations 3.4",
	)
}
