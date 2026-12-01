package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UploadLogStatusEnumType("")

// UploadLogStatusEnumType is the OCPP 2.0.1 enumeration
// UploadLogStatusEnumType.
//
// Part 2 says that UploadLogStatusEnumType is used by:
// logStatusNotification:LogStatusNotificationRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.87
// UploadLogStatusEnumType.
type UploadLogStatusEnumType string

// [UploadLogStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.87.
const (
	// UploadLogStatusEnumTypeBadMessage is "BadMessage": "A badly formatted
	// packet or other protocol incompatibility was detected."
	UploadLogStatusEnumTypeBadMessage UploadLogStatusEnumType = "BadMessage"
	// UploadLogStatusEnumTypeIdle is "Idle": "The Charging Station is not
	// uploading a log file. Idle SHALL only be used when the message was
	// triggered by a TriggerMessageRequest."
	UploadLogStatusEnumTypeIdle UploadLogStatusEnumType = "Idle"
	// UploadLogStatusEnumTypeNotSupportedOperation is
	// "NotSupportedOperation": "The server does not support the operation"
	UploadLogStatusEnumTypeNotSupportedOperation UploadLogStatusEnumType = "NotSupportedOperation"
	// UploadLogStatusEnumTypePermissionDenied is "PermissionDenied":
	// "Insufficient permissions to perform the operation."
	UploadLogStatusEnumTypePermissionDenied UploadLogStatusEnumType = "PermissionDenied"
	// UploadLogStatusEnumTypeUploaded is "Uploaded": "File has been uploaded
	// successfully."
	UploadLogStatusEnumTypeUploaded UploadLogStatusEnumType = "Uploaded"
	// UploadLogStatusEnumTypeUploadFailure is "UploadFailure": "Failed to
	// upload the requested file."
	UploadLogStatusEnumTypeUploadFailure UploadLogStatusEnumType = "UploadFailure"
	// UploadLogStatusEnumTypeUploading is "Uploading": "File is being
	// uploaded."
	UploadLogStatusEnumTypeUploading UploadLogStatusEnumType = "Uploading"
	// UploadLogStatusEnumTypeAcceptedCanceled is "AcceptedCanceled":
	// "On-going log upload is canceled and new request to upload log has been
	// accepted."
	UploadLogStatusEnumTypeAcceptedCanceled UploadLogStatusEnumType = "AcceptedCanceled"
)

// IsValid reports whether the value is one of the [UploadLogStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.87.
func (u UploadLogStatusEnumType) IsValid() bool {
	switch u {
	case UploadLogStatusEnumTypeBadMessage,
		UploadLogStatusEnumTypeIdle,
		UploadLogStatusEnumTypeNotSupportedOperation,
		UploadLogStatusEnumTypePermissionDenied,
		UploadLogStatusEnumTypeUploaded,
		UploadLogStatusEnumTypeUploadFailure,
		UploadLogStatusEnumTypeUploading,
		UploadLogStatusEnumTypeAcceptedCanceled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UploadLogStatusEnumType) String() string {
	return string(u)
}

// ParseUploadLogStatusEnumType returns the [UploadLogStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.87. The match is case-sensitive and input is not
// trimmed. For example, ParseUploadLogStatusEnumType("BadMessage") returns
// UploadLogStatusEnumTypeBadMessage, but
// ParseUploadLogStatusEnumType("badmessage") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UploadLogStatusEnumType values of section 3.87.
func ParseUploadLogStatusEnumType(
	input string,
) (UploadLogStatusEnumType, error) {
	return parseEnum[UploadLogStatusEnumType](
		input,
		"UploadLogStatusEnumType",
		"Enumerations 3.87",
	)
}
