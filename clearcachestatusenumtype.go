package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearCacheStatusEnumType("")

// ClearCacheStatusEnumType is the OCPP 2.0.1 enumeration
// ClearCacheStatusEnumType: "Status returned in response to
// ClearCacheRequest."
//
// Part 2 says that ClearCacheStatusEnumType is used by:
// clearCache:ClearCacheResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.17
// ClearCacheStatusEnumType.
type ClearCacheStatusEnumType string

// [ClearCacheStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.17.
const (
	// ClearCacheStatusEnumTypeAccepted is "Accepted": "Command has been
	// executed."
	ClearCacheStatusEnumTypeAccepted ClearCacheStatusEnumType = "Accepted"
	// ClearCacheStatusEnumTypeRejected is "Rejected": "Command has not been
	// executed."
	ClearCacheStatusEnumTypeRejected ClearCacheStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the [ClearCacheStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.17.
func (c ClearCacheStatusEnumType) IsValid() bool {
	switch c {
	case ClearCacheStatusEnumTypeAccepted,
		ClearCacheStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearCacheStatusEnumType) String() string {
	return string(c)
}

// ParseClearCacheStatusEnumType returns the [ClearCacheStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.17. The match is case-sensitive and input is not
// trimmed. For example, ParseClearCacheStatusEnumType("Accepted") returns
// ClearCacheStatusEnumTypeAccepted, but
// ParseClearCacheStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearCacheStatusEnumType values of section 3.17.
func ParseClearCacheStatusEnumType(
	input string,
) (ClearCacheStatusEnumType, error) {
	return parseEnum[ClearCacheStatusEnumType](
		input,
		"ClearCacheStatusEnumType",
		"Enumerations 3.17",
	)
}
