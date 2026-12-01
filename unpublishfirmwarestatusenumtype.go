package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnpublishFirmwareStatusEnumType("")

// UnpublishFirmwareStatusEnumType is the OCPP 2.0.1 enumeration
// UnpublishFirmwareStatusEnumType: "Status for when publishing a Firmware."
//
// Part 2 says that UnpublishFirmwareStatusEnumType is used by:
// unpublishFirmware:UnpublishFirmwareResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.84
// UnpublishFirmwareStatusEnumType.
type UnpublishFirmwareStatusEnumType string

// [UnpublishFirmwareStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.84.
const (
	// UnpublishFirmwareStatusEnumTypeDownloadOngoing is "DownloadOngoing":
	// "Intermediate state. Firmware is being downloaded."
	UnpublishFirmwareStatusEnumTypeDownloadOngoing UnpublishFirmwareStatusEnumType = "DownloadOngoing"
	// UnpublishFirmwareStatusEnumTypeNoFirmware is "NoFirmware": "There is no
	// published file."
	UnpublishFirmwareStatusEnumTypeNoFirmware UnpublishFirmwareStatusEnumType = "NoFirmware"
	// UnpublishFirmwareStatusEnumTypeUnpublished is "Unpublished":
	// "Successful end state. Firmware file no longer being published."
	UnpublishFirmwareStatusEnumTypeUnpublished UnpublishFirmwareStatusEnumType = "Unpublished"
)

// IsValid reports whether the value is one of the
// [UnpublishFirmwareStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.84.
func (u UnpublishFirmwareStatusEnumType) IsValid() bool {
	switch u {
	case UnpublishFirmwareStatusEnumTypeDownloadOngoing,
		UnpublishFirmwareStatusEnumTypeNoFirmware,
		UnpublishFirmwareStatusEnumTypeUnpublished:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UnpublishFirmwareStatusEnumType) String() string {
	return string(u)
}

// ParseUnpublishFirmwareStatusEnumType returns the
// [UnpublishFirmwareStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.84. The match is
// case-sensitive and input is not trimmed. For example,
// ParseUnpublishFirmwareStatusEnumType("DownloadOngoing") returns
// UnpublishFirmwareStatusEnumTypeDownloadOngoing, but
// ParseUnpublishFirmwareStatusEnumType("downloadongoing") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UnpublishFirmwareStatusEnumType values of section 3.84.
func ParseUnpublishFirmwareStatusEnumType(
	input string,
) (UnpublishFirmwareStatusEnumType, error) {
	return parseEnum[UnpublishFirmwareStatusEnumType](
		input,
		"UnpublishFirmwareStatusEnumType",
		"Enumerations 3.84",
	)
}
