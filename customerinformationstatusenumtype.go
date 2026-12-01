package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CustomerInformationStatusEnumType("")

// CustomerInformationStatusEnumType is the OCPP 2.0.1 enumeration
// CustomerInformationStatusEnumType: "Status in CancelReservationResponse."
//
// Part 2 says that CustomerInformationStatusEnumType is used by:
// customerInformation:CustomerInformationResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.25
// CustomerInformationStatusEnumType.
type CustomerInformationStatusEnumType string

// [CustomerInformationStatusEnumType] values, as defined in OCPP 2.0.1
// Edition 4, Part 2, Enumerations, section 3.25.
const (
	// CustomerInformationStatusEnumTypeAccepted is "Accepted": "The Charging
	// Station accepted the message."
	CustomerInformationStatusEnumTypeAccepted CustomerInformationStatusEnumType = "Accepted"
	// CustomerInformationStatusEnumTypeRejected is "Rejected": "When the
	// Charging Station is in a state where it cannot process this request."
	CustomerInformationStatusEnumTypeRejected CustomerInformationStatusEnumType = "Rejected"
	// CustomerInformationStatusEnumTypeInvalid is "Invalid": "In a request to
	// the Charging Station no reference to a customer is included."
	CustomerInformationStatusEnumTypeInvalid CustomerInformationStatusEnumType = "Invalid"
)

// IsValid reports whether the value is one of the
// [CustomerInformationStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.25.
func (c CustomerInformationStatusEnumType) IsValid() bool {
	switch c {
	case CustomerInformationStatusEnumTypeAccepted,
		CustomerInformationStatusEnumTypeRejected,
		CustomerInformationStatusEnumTypeInvalid:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CustomerInformationStatusEnumType) String() string {
	return string(c)
}

// ParseCustomerInformationStatusEnumType returns the
// [CustomerInformationStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.25. The
// match is case-sensitive and input is not trimmed. For example,
// ParseCustomerInformationStatusEnumType("Accepted") returns
// CustomerInformationStatusEnumTypeAccepted, but
// ParseCustomerInformationStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CustomerInformationStatusEnumType values of section 3.25.
func ParseCustomerInformationStatusEnumType(
	input string,
) (CustomerInformationStatusEnumType, error) {
	return parseEnum[CustomerInformationStatusEnumType](
		input,
		"CustomerInformationStatusEnumType",
		"Enumerations 3.25",
	)
}
