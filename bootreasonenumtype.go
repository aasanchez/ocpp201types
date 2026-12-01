package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = BootReasonEnumType("")

// BootReasonEnumType is the OCPP 2.0.1 enumeration BootReasonEnumType.
//
// Part 2 says that BootReasonEnumType is used by:
// bootNotification:BootNotificationRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.5
// BootReasonEnumType.
type BootReasonEnumType string

// [BootReasonEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.5.
const (
	// BootReasonEnumTypeApplicationReset is "ApplicationReset": "The Charging
	// Station rebooted due to an application error."
	BootReasonEnumTypeApplicationReset BootReasonEnumType = "ApplicationReset"
	// BootReasonEnumTypeFirmwareUpdate is "FirmwareUpdate": "The Charging
	// Station rebooted due to a firmware update."
	BootReasonEnumTypeFirmwareUpdate BootReasonEnumType = "FirmwareUpdate"
	// BootReasonEnumTypeLocalReset is "LocalReset": "The Charging Station
	// rebooted due to a local reset command."
	BootReasonEnumTypeLocalReset BootReasonEnumType = "LocalReset"
	// BootReasonEnumTypePowerUp is "PowerUp": "The Charging Station powered
	// up and registers itself with the CSMS."
	BootReasonEnumTypePowerUp BootReasonEnumType = "PowerUp"
	// BootReasonEnumTypeRemoteReset is "RemoteReset": "The Charging Station
	// rebooted due to a remote reset command."
	BootReasonEnumTypeRemoteReset BootReasonEnumType = "RemoteReset"
	// BootReasonEnumTypeScheduledReset is "ScheduledReset": "The Charging
	// Station rebooted due to a scheduled reset command."
	BootReasonEnumTypeScheduledReset BootReasonEnumType = "ScheduledReset"
	// BootReasonEnumTypeTriggered is "Triggered": "Requested by the CSMS via
	// a TriggerMessage"
	BootReasonEnumTypeTriggered BootReasonEnumType = "Triggered"
	// BootReasonEnumTypeUnknown is "Unknown": "The boot reason is unknown."
	BootReasonEnumTypeUnknown BootReasonEnumType = "Unknown"
	// BootReasonEnumTypeWatchdog is "Watchdog": "The Charging Station
	// rebooted due to an elapsed watchdog timer."
	BootReasonEnumTypeWatchdog BootReasonEnumType = "Watchdog"
)

// IsValid reports whether the value is one of the [BootReasonEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.5.
func (b BootReasonEnumType) IsValid() bool {
	switch b {
	case BootReasonEnumTypeApplicationReset,
		BootReasonEnumTypeFirmwareUpdate,
		BootReasonEnumTypeLocalReset,
		BootReasonEnumTypePowerUp,
		BootReasonEnumTypeRemoteReset,
		BootReasonEnumTypeScheduledReset,
		BootReasonEnumTypeTriggered,
		BootReasonEnumTypeUnknown,
		BootReasonEnumTypeWatchdog:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (b BootReasonEnumType) String() string {
	return string(b)
}

// ParseBootReasonEnumType returns the [BootReasonEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.5. The match is case-sensitive and input is not trimmed. For
// example, ParseBootReasonEnumType("ApplicationReset") returns
// BootReasonEnumTypeApplicationReset, but
// ParseBootReasonEnumType("applicationreset") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     BootReasonEnumType values of section 3.5.
func ParseBootReasonEnumType(
	input string,
) (BootReasonEnumType, error) {
	return parseEnum[BootReasonEnumType](
		input,
		"BootReasonEnumType",
		"Enumerations 3.5",
	)
}
