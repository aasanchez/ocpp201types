package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearMessageStatusEnumType("")

// ClearMessageStatusEnumType is the OCPP 2.0.1 enumeration
// ClearMessageStatusEnumType: "Result for a ClearDisplayMessageRequest as
// used in a ClearDisplayMessageResponse."
//
// Part 2 says that ClearMessageStatusEnumType is used by:
// clearDisplayMessage:ClearDisplayMessageResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.19
// ClearMessageStatusEnumType.
type ClearMessageStatusEnumType string

// [ClearMessageStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.19.
const (
	// ClearMessageStatusEnumTypeAccepted is "Accepted": "Request successfully
	// executed: message cleared."
	ClearMessageStatusEnumTypeAccepted ClearMessageStatusEnumType = "Accepted"
	// ClearMessageStatusEnumTypeUnknown is "Unknown": "Given message (based
	// on the id) not known."
	ClearMessageStatusEnumTypeUnknown ClearMessageStatusEnumType = "Unknown"
)

// IsValid reports whether the value is one of the
// [ClearMessageStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.19.
func (c ClearMessageStatusEnumType) IsValid() bool {
	switch c {
	case ClearMessageStatusEnumTypeAccepted,
		ClearMessageStatusEnumTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearMessageStatusEnumType) String() string {
	return string(c)
}

// ParseClearMessageStatusEnumType returns the [ClearMessageStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.19. The match is case-sensitive and input is not
// trimmed. For example, ParseClearMessageStatusEnumType("Accepted") returns
// ClearMessageStatusEnumTypeAccepted, but
// ParseClearMessageStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearMessageStatusEnumType values of section 3.19.
func ParseClearMessageStatusEnumType(
	input string,
) (ClearMessageStatusEnumType, error) {
	return parseEnum[ClearMessageStatusEnumType](
		input,
		"ClearMessageStatusEnumType",
		"Enumerations 3.19",
	)
}
