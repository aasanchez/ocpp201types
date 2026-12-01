package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PublishFirmwareStatusEnumType("")

// PublishFirmwareStatusEnumType is the OCPP 2.0.1 enumeration
// PublishFirmwareStatusEnumType: "Status for when publishing a Firmware."
//
// Part 2 says that PublishFirmwareStatusEnumType is used by:
// publishFirmwareStatusNotification:PublishFirmwareStatusNotificationRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.65
// PublishFirmwareStatusEnumType.
type PublishFirmwareStatusEnumType string

// [PublishFirmwareStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.65.
const (
	// PublishFirmwareStatusEnumTypeIdle is "Idle". Section 3.65 gives it no
	// description.
	PublishFirmwareStatusEnumTypeIdle PublishFirmwareStatusEnumType = "Idle"
	// PublishFirmwareStatusEnumTypeDownloadScheduled is "DownloadScheduled":
	// "Intermediate state. Downloading of new firmware has been scheduled."
	PublishFirmwareStatusEnumTypeDownloadScheduled PublishFirmwareStatusEnumType = "DownloadScheduled"
	// PublishFirmwareStatusEnumTypeDownloading is "Downloading":
	// "Intermediate state. Firmware is being downloaded."
	PublishFirmwareStatusEnumTypeDownloading PublishFirmwareStatusEnumType = "Downloading"
	// PublishFirmwareStatusEnumTypeDownloaded is "Downloaded": "Intermediate
	// state. New firmware has been downloaded by Charging Station."
	PublishFirmwareStatusEnumTypeDownloaded PublishFirmwareStatusEnumType = "Downloaded"
	// PublishFirmwareStatusEnumTypePublished is "Published": "The firmware
	// has been successfully published."
	PublishFirmwareStatusEnumTypePublished PublishFirmwareStatusEnumType = "Published"
	// PublishFirmwareStatusEnumTypeDownloadFailed is "DownloadFailed":
	// "Failure end state. Charging Station failed to download firmware."
	PublishFirmwareStatusEnumTypeDownloadFailed PublishFirmwareStatusEnumType = "DownloadFailed"
	// PublishFirmwareStatusEnumTypeDownloadPaused is "DownloadPaused":
	// "Intermediate state. Downloading has been paused."
	PublishFirmwareStatusEnumTypeDownloadPaused PublishFirmwareStatusEnumType = "DownloadPaused"
	// PublishFirmwareStatusEnumTypeInvalidChecksum is "InvalidChecksum":
	// "Failure end state. The firmware checksum is not matching."
	PublishFirmwareStatusEnumTypeInvalidChecksum PublishFirmwareStatusEnumType = "InvalidChecksum"
	// PublishFirmwareStatusEnumTypeChecksumVerified is "ChecksumVerified":
	// "Intermediate state. The Firmware checksum is successfully verified."
	PublishFirmwareStatusEnumTypeChecksumVerified PublishFirmwareStatusEnumType = "ChecksumVerified"
	// PublishFirmwareStatusEnumTypePublishFailed is "PublishFailed":
	// "Publishing the new firmware has failed."
	PublishFirmwareStatusEnumTypePublishFailed PublishFirmwareStatusEnumType = "PublishFailed"
)

// IsValid reports whether the value is one of the
// [PublishFirmwareStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.65.
func (p PublishFirmwareStatusEnumType) IsValid() bool {
	switch p {
	case PublishFirmwareStatusEnumTypeIdle,
		PublishFirmwareStatusEnumTypeDownloadScheduled,
		PublishFirmwareStatusEnumTypeDownloading,
		PublishFirmwareStatusEnumTypeDownloaded,
		PublishFirmwareStatusEnumTypePublished,
		PublishFirmwareStatusEnumTypeDownloadFailed,
		PublishFirmwareStatusEnumTypeDownloadPaused,
		PublishFirmwareStatusEnumTypeInvalidChecksum,
		PublishFirmwareStatusEnumTypeChecksumVerified,
		PublishFirmwareStatusEnumTypePublishFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PublishFirmwareStatusEnumType) String() string {
	return string(p)
}

// ParsePublishFirmwareStatusEnumType returns the
// [PublishFirmwareStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.65. The match is
// case-sensitive and input is not trimmed. For example,
// ParsePublishFirmwareStatusEnumType("Idle") returns
// PublishFirmwareStatusEnumTypeIdle, but
// ParsePublishFirmwareStatusEnumType("idle") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PublishFirmwareStatusEnumType values of section 3.65.
func ParsePublishFirmwareStatusEnumType(
	input string,
) (PublishFirmwareStatusEnumType, error) {
	return parseEnum[PublishFirmwareStatusEnumType](
		input,
		"PublishFirmwareStatusEnumType",
		"Enumerations 3.65",
	)
}
