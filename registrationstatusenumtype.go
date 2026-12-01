package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RegistrationStatusEnumType("")

// RegistrationStatusEnumType is the OCPP 2.0.1 enumeration
// RegistrationStatusEnumType: "Result of registration in response to
// BootNotificationRequest."
//
// Part 2 says that RegistrationStatusEnumType is used by:
// bootNotification:BootNotificationResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.69
// RegistrationStatusEnumType.
type RegistrationStatusEnumType string

// [RegistrationStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.69.
const (
	// RegistrationStatusEnumTypeAccepted is "Accepted": "Charging Station is
	// accepted by the CSMS."
	RegistrationStatusEnumTypeAccepted RegistrationStatusEnumType = "Accepted"
	// RegistrationStatusEnumTypePending is "Pending": "CSMS is not yet ready
	// to accept the Charging Station. CSMS may send messages to retrieve
	// information or prepare the Charging Station."
	RegistrationStatusEnumTypePending RegistrationStatusEnumType = "Pending"
	// RegistrationStatusEnumTypeRejected is "Rejected": "Charging Station is
	// not accepted by CSMS. This may happen when the Charging Station id is
	// not known by CSMS."
	RegistrationStatusEnumTypeRejected RegistrationStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [RegistrationStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.69.
func (r RegistrationStatusEnumType) IsValid() bool {
	switch r {
	case RegistrationStatusEnumTypeAccepted,
		RegistrationStatusEnumTypePending,
		RegistrationStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r RegistrationStatusEnumType) String() string {
	return string(r)
}

// ParseRegistrationStatusEnumType returns the [RegistrationStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.69. The match is case-sensitive and input is not
// trimmed. For example, ParseRegistrationStatusEnumType("Accepted") returns
// RegistrationStatusEnumTypeAccepted, but
// ParseRegistrationStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RegistrationStatusEnumType values of section 3.69.
func ParseRegistrationStatusEnumType(
	input string,
) (RegistrationStatusEnumType, error) {
	return parseEnum[RegistrationStatusEnumType](
		input,
		"RegistrationStatusEnumType",
		"Enumerations 3.69",
	)
}
