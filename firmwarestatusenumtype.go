package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = FirmwareStatusEnumType("")

// FirmwareStatusEnumType is the OCPP 2.0.1 enumeration
// FirmwareStatusEnumType: "Status of a firmware download. A value with
// "Intermediate state" in the description, is an intermediate state, update
// process is not finished. A value with "Failure end state" in the
// description, is an end state, update process has stopped, update failed. A
// value with "Successful end state" in the description, is an end state,
// update process has stopped, update successful."
//
// Part 2 says that FirmwareStatusEnumType is used by:
// firmwareStatusNotification:FirmwareStatusNotificationRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.33
// FirmwareStatusEnumType.
type FirmwareStatusEnumType string

// [FirmwareStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.33.
const (
	// FirmwareStatusEnumTypeDownloaded is "Downloaded": "Intermediate state.
	// New firmware has been downloaded by Charging Station."
	FirmwareStatusEnumTypeDownloaded FirmwareStatusEnumType = "Downloaded"
	// FirmwareStatusEnumTypeDownloadFailed is "DownloadFailed": "Failure end
	// state. Charging Station failed to download firmware."
	FirmwareStatusEnumTypeDownloadFailed FirmwareStatusEnumType = "DownloadFailed"
	// FirmwareStatusEnumTypeDownloading is "Downloading": "Intermediate
	// state. Firmware is being downloaded."
	FirmwareStatusEnumTypeDownloading FirmwareStatusEnumType = "Downloading"
	// FirmwareStatusEnumTypeDownloadScheduled is "DownloadScheduled":
	// "Intermediate state. Downloading of new firmware has been scheduled."
	FirmwareStatusEnumTypeDownloadScheduled FirmwareStatusEnumType = "DownloadScheduled"
	// FirmwareStatusEnumTypeDownloadPaused is "DownloadPaused": "Intermediate
	// state. Downloading has been paused."
	FirmwareStatusEnumTypeDownloadPaused FirmwareStatusEnumType = "DownloadPaused"
	// FirmwareStatusEnumTypeIdle is "Idle": "Charging Station is not
	// performing firmware update related tasks. Status Idle SHALL only be
	// used as in a FirmwareStatusNotificationRequest that was triggered by
	// TriggerMessageRequest."
	FirmwareStatusEnumTypeIdle FirmwareStatusEnumType = "Idle"
	// FirmwareStatusEnumTypeInstallationFailed is "InstallationFailed":
	// "Failure end state. Installation of new firmware has failed."
	FirmwareStatusEnumTypeInstallationFailed FirmwareStatusEnumType = "InstallationFailed"
	// FirmwareStatusEnumTypeInstalling is "Installing": "Intermediate state.
	// Firmware is being installed."
	FirmwareStatusEnumTypeInstalling FirmwareStatusEnumType = "Installing"
	// FirmwareStatusEnumTypeInstalled is "Installed": "Successful end state.
	// New firmware has successfully been installed in Charging Station."
	FirmwareStatusEnumTypeInstalled FirmwareStatusEnumType = "Installed"
	// FirmwareStatusEnumTypeInstallRebooting is "InstallRebooting":
	// "Intermediate state. Charging Station is about to reboot to activate
	// new firmware. If sent before installing the firmware, it indicates the
	// Charging Station is about to reboot to start installing new firmware.
	// If sent after installing the new firmware, it indicates the Charging
	// Station has finished installing, but requires a reboot to activate the
	// new firmware, which will be done automatically when idle. This status
	// MAY be omitted if a reboot is an integral part of the installation and
	// cannot be reported separately."
	FirmwareStatusEnumTypeInstallRebooting FirmwareStatusEnumType = "InstallRebooting"
	// FirmwareStatusEnumTypeInstallScheduled is "InstallScheduled":
	// "Intermediate state. Installation of the downloaded firmware is
	// scheduled to take place on installDateTime given in UpdateFirmware
	// request."
	FirmwareStatusEnumTypeInstallScheduled FirmwareStatusEnumType = "InstallScheduled"
	// FirmwareStatusEnumTypeInstallVerificationFailed is
	// "InstallVerificationFailed": "Failure end state. Verification of the
	// new firmware (e.g. using a checksum or some other means) has failed and
	// installation will not proceed. (Final failure state)"
	FirmwareStatusEnumTypeInstallVerificationFailed FirmwareStatusEnumType = "InstallVerificationFailed"
	// FirmwareStatusEnumTypeInvalidSignature is "InvalidSignature": "Failure
	// end state. The firmware signature is not valid."
	FirmwareStatusEnumTypeInvalidSignature FirmwareStatusEnumType = "InvalidSignature"
	// FirmwareStatusEnumTypeSignatureVerified is "SignatureVerified":
	// "Intermediate state. Provide signature successfully verified."
	FirmwareStatusEnumTypeSignatureVerified FirmwareStatusEnumType = "SignatureVerified"
)

// IsValid reports whether the value is one of the [FirmwareStatusEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.33.
func (f FirmwareStatusEnumType) IsValid() bool {
	switch f {
	case FirmwareStatusEnumTypeDownloaded,
		FirmwareStatusEnumTypeDownloadFailed,
		FirmwareStatusEnumTypeDownloading,
		FirmwareStatusEnumTypeDownloadScheduled,
		FirmwareStatusEnumTypeDownloadPaused,
		FirmwareStatusEnumTypeIdle,
		FirmwareStatusEnumTypeInstallationFailed,
		FirmwareStatusEnumTypeInstalling,
		FirmwareStatusEnumTypeInstalled,
		FirmwareStatusEnumTypeInstallRebooting,
		FirmwareStatusEnumTypeInstallScheduled,
		FirmwareStatusEnumTypeInstallVerificationFailed,
		FirmwareStatusEnumTypeInvalidSignature,
		FirmwareStatusEnumTypeSignatureVerified:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (f FirmwareStatusEnumType) String() string {
	return string(f)
}

// ParseFirmwareStatusEnumType returns the [FirmwareStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.33. The match is case-sensitive and input is not
// trimmed. For example, ParseFirmwareStatusEnumType("Downloaded") returns
// FirmwareStatusEnumTypeDownloaded, but
// ParseFirmwareStatusEnumType("downloaded") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     FirmwareStatusEnumType values of section 3.33.
func ParseFirmwareStatusEnumType(
	input string,
) (FirmwareStatusEnumType, error) {
	return parseEnum[FirmwareStatusEnumType](
		input,
		"FirmwareStatusEnumType",
		"Enumerations 3.33",
	)
}
