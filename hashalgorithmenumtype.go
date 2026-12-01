package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = HashAlgorithmEnumType("")

// HashAlgorithmEnumType is the OCPP 2.0.1 enumeration HashAlgorithmEnumType.
//
// Part 2 says that HashAlgorithmEnumType is used by:
// Common:CertificateHashDataType, Common:OCSPRequestDataType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.42
// HashAlgorithmEnumType.
type HashAlgorithmEnumType string

// [HashAlgorithmEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.42.
const (
	// HashAlgorithmEnumTypeSHA256 is "SHA256": "SHA-256 hash algorithm."
	HashAlgorithmEnumTypeSHA256 HashAlgorithmEnumType = "SHA256"
	// HashAlgorithmEnumTypeSHA384 is "SHA384": "SHA-384 hash algorithm."
	HashAlgorithmEnumTypeSHA384 HashAlgorithmEnumType = "SHA384"
	// HashAlgorithmEnumTypeSHA512 is "SHA512": "SHA-512 hash algorithm."
	HashAlgorithmEnumTypeSHA512 HashAlgorithmEnumType = "SHA512"
)

// IsValid reports whether the value is one of the [HashAlgorithmEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.42.
func (h HashAlgorithmEnumType) IsValid() bool {
	switch h {
	case HashAlgorithmEnumTypeSHA256,
		HashAlgorithmEnumTypeSHA384,
		HashAlgorithmEnumTypeSHA512:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (h HashAlgorithmEnumType) String() string {
	return string(h)
}

// ParseHashAlgorithmEnumType returns the [HashAlgorithmEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.42. The match is case-sensitive and input is not trimmed. For
// example, ParseHashAlgorithmEnumType("SHA256") returns
// HashAlgorithmEnumTypeSHA256, but ParseHashAlgorithmEnumType("sha256")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     HashAlgorithmEnumType values of section 3.42.
func ParseHashAlgorithmEnumType(
	input string,
) (HashAlgorithmEnumType, error) {
	return parseEnum[HashAlgorithmEnumType](
		input,
		"HashAlgorithmEnumType",
		"Enumerations 3.42",
	)
}
