package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DataTransferStatusEnumType("")

// DataTransferStatusEnumType is the OCPP 2.0.1 enumeration
// DataTransferStatusEnumType: "Status in DataTransferResponse."
//
// Part 2 says that DataTransferStatusEnumType is used by:
// dataTransfer:DataTransferResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.27
// DataTransferStatusEnumType.
type DataTransferStatusEnumType string

// [DataTransferStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.27.
const (
	// DataTransferStatusEnumTypeAccepted is "Accepted": "Message has been
	// accepted and the contained request is accepted."
	DataTransferStatusEnumTypeAccepted DataTransferStatusEnumType = "Accepted"
	// DataTransferStatusEnumTypeRejected is "Rejected": "Message has been
	// accepted but the contained request is rejected."
	DataTransferStatusEnumTypeRejected DataTransferStatusEnumType = "Rejected"
	// DataTransferStatusEnumTypeUnknownMessageId is "UnknownMessageId":
	// "Message could not be interpreted due to unknown messageId string."
	DataTransferStatusEnumTypeUnknownMessageId DataTransferStatusEnumType = "UnknownMessageId"
	// DataTransferStatusEnumTypeUnknownVendorId is "UnknownVendorId":
	// "Message could not be interpreted due to unknown vendorId string."
	DataTransferStatusEnumTypeUnknownVendorId DataTransferStatusEnumType = "UnknownVendorId"
)

// IsValid reports whether the value is one of the
// [DataTransferStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.27.
func (d DataTransferStatusEnumType) IsValid() bool {
	switch d {
	case DataTransferStatusEnumTypeAccepted,
		DataTransferStatusEnumTypeRejected,
		DataTransferStatusEnumTypeUnknownMessageId,
		DataTransferStatusEnumTypeUnknownVendorId:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DataTransferStatusEnumType) String() string {
	return string(d)
}

// ParseDataTransferStatusEnumType returns the [DataTransferStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.27. The match is case-sensitive and input is not
// trimmed. For example, ParseDataTransferStatusEnumType("Accepted") returns
// DataTransferStatusEnumTypeAccepted, but
// ParseDataTransferStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DataTransferStatusEnumType values of section 3.27.
func ParseDataTransferStatusEnumType(
	input string,
) (DataTransferStatusEnumType, error) {
	return parseEnum[DataTransferStatusEnumType](
		input,
		"DataTransferStatusEnumType",
		"Enumerations 3.27",
	)
}
