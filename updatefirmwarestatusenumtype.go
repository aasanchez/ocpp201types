package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateFirmwareStatusEnumType("")

// UpdateFirmwareStatusEnumType is the OCPP 2.0.1 enumeration
// UpdateFirmwareStatusEnumType: "Generic message response status"
//
// Part 2 says that UpdateFirmwareStatusEnumType is used by:
// updateFirmware:UpdateFirmwareResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.86
// UpdateFirmwareStatusEnumType.
type UpdateFirmwareStatusEnumType string

// [UpdateFirmwareStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.86.
const (
	// UpdateFirmwareStatusEnumTypeAccepted is "Accepted": "Accepted this
	// firmware update request. This does not mean the firmware update is
	// successful, the Charging Station will now start the firmware update
	// process."
	UpdateFirmwareStatusEnumTypeAccepted UpdateFirmwareStatusEnumType = "Accepted"
	// UpdateFirmwareStatusEnumTypeRejected is "Rejected": "Firmware update
	// request rejected."
	UpdateFirmwareStatusEnumTypeRejected UpdateFirmwareStatusEnumType = "Rejected"
	// UpdateFirmwareStatusEnumTypeAcceptedCanceled is "AcceptedCanceled":
	// "Accepted this firmware update request, but in doing this has canceled
	// an ongoing firmware update."
	UpdateFirmwareStatusEnumTypeAcceptedCanceled UpdateFirmwareStatusEnumType = "AcceptedCanceled"
	// UpdateFirmwareStatusEnumTypeInvalidCertificate is "InvalidCertificate":
	// "The certificate is invalid."
	UpdateFirmwareStatusEnumTypeInvalidCertificate UpdateFirmwareStatusEnumType = "InvalidCertificate"
	// UpdateFirmwareStatusEnumTypeRevokedCertificate is "RevokedCertificate":
	// "Failure end state. The Firmware Signing certificate has been revoked."
	UpdateFirmwareStatusEnumTypeRevokedCertificate UpdateFirmwareStatusEnumType = "RevokedCertificate"
)

// IsValid reports whether the value is one of the
// [UpdateFirmwareStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.86.
func (u UpdateFirmwareStatusEnumType) IsValid() bool {
	switch u {
	case UpdateFirmwareStatusEnumTypeAccepted,
		UpdateFirmwareStatusEnumTypeRejected,
		UpdateFirmwareStatusEnumTypeAcceptedCanceled,
		UpdateFirmwareStatusEnumTypeInvalidCertificate,
		UpdateFirmwareStatusEnumTypeRevokedCertificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UpdateFirmwareStatusEnumType) String() string {
	return string(u)
}

// ParseUpdateFirmwareStatusEnumType returns the
// [UpdateFirmwareStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.86. The match is
// case-sensitive and input is not trimmed. For example,
// ParseUpdateFirmwareStatusEnumType("Accepted") returns
// UpdateFirmwareStatusEnumTypeAccepted, but
// ParseUpdateFirmwareStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UpdateFirmwareStatusEnumType values of section 3.86.
func ParseUpdateFirmwareStatusEnumType(
	input string,
) (UpdateFirmwareStatusEnumType, error) {
	return parseEnum[UpdateFirmwareStatusEnumType](
		input,
		"UpdateFirmwareStatusEnumType",
		"Enumerations 3.86",
	)
}
