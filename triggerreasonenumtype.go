package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerReasonEnumType("")

// TriggerReasonEnumType is the OCPP 2.0.1 enumeration TriggerReasonEnumType:
// "Reason that triggered a transactionEventRequest."
//
// Part 2 says that TriggerReasonEnumType is used by:
// transactionEvent:TransactionEventRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.82
// TriggerReasonEnumType.
type TriggerReasonEnumType string

// [TriggerReasonEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.82.
const (
	// TriggerReasonEnumTypeAuthorized is "Authorized": "Charging is
	// authorized, by any means. Might be an RFID, or other authorization
	// means."
	TriggerReasonEnumTypeAuthorized TriggerReasonEnumType = "Authorized"
	// TriggerReasonEnumTypeCablePluggedIn is "CablePluggedIn": "Cable is
	// plugged in and EVDetected."
	TriggerReasonEnumTypeCablePluggedIn TriggerReasonEnumType = "CablePluggedIn"
	// TriggerReasonEnumTypeChargingRateChanged is "ChargingRateChanged":
	// "Rate of charging changed by more than LimitChangeSignificance."
	TriggerReasonEnumTypeChargingRateChanged TriggerReasonEnumType = "ChargingRateChanged"
	// TriggerReasonEnumTypeChargingStateChanged is "ChargingStateChanged":
	// "Charging State changed."
	TriggerReasonEnumTypeChargingStateChanged TriggerReasonEnumType = "ChargingStateChanged"
	// TriggerReasonEnumTypeDeauthorized is "Deauthorized": "The transaction
	// was stopped because of the authorization status in the response to a
	// transactionEventRequest."
	TriggerReasonEnumTypeDeauthorized TriggerReasonEnumType = "Deauthorized"
	// TriggerReasonEnumTypeEnergyLimitReached is "EnergyLimitReached":
	// "Maximum energy of charging reached. For example: in a pre-paid
	// charging solution"
	TriggerReasonEnumTypeEnergyLimitReached TriggerReasonEnumType = "EnergyLimitReached"
	// TriggerReasonEnumTypeEVCommunicationLost is "EVCommunicationLost":
	// "Communication with EV lost, for example: cable disconnected."
	TriggerReasonEnumTypeEVCommunicationLost TriggerReasonEnumType = "EVCommunicationLost"
	// TriggerReasonEnumTypeEVConnectTimeout is "EVConnectTimeout": "EV not
	// connected before the connection is timed out."
	TriggerReasonEnumTypeEVConnectTimeout TriggerReasonEnumType = "EVConnectTimeout"
	// TriggerReasonEnumTypeMeterValueClock is "MeterValueClock": "Needed to
	// send a clock aligned meter value"
	TriggerReasonEnumTypeMeterValueClock TriggerReasonEnumType = "MeterValueClock"
	// TriggerReasonEnumTypeMeterValuePeriodic is "MeterValuePeriodic":
	// "Needed to send a periodic meter value"
	TriggerReasonEnumTypeMeterValuePeriodic TriggerReasonEnumType = "MeterValuePeriodic"
	// TriggerReasonEnumTypeTimeLimitReached is "TimeLimitReached": "Maximum
	// time of charging reached. For example: in a pre-paid charging solution"
	TriggerReasonEnumTypeTimeLimitReached TriggerReasonEnumType = "TimeLimitReached"
	// TriggerReasonEnumTypeTrigger is "Trigger": "Requested by the CSMS via a
	// TriggerMessageRequest."
	TriggerReasonEnumTypeTrigger TriggerReasonEnumType = "Trigger"
	// TriggerReasonEnumTypeUnlockCommand is "UnlockCommand": "CSMS sent an
	// Unlock Connector command."
	TriggerReasonEnumTypeUnlockCommand TriggerReasonEnumType = "UnlockCommand"
	// TriggerReasonEnumTypeStopAuthorized is "StopAuthorized": "An EV Driver
	// has been authorized to stop charging. For example: By swiping an RFID
	// card."
	TriggerReasonEnumTypeStopAuthorized TriggerReasonEnumType = "StopAuthorized"
	// TriggerReasonEnumTypeEVDeparted is "EVDeparted": "EV departed. For
	// example: When a departing EV triggers a parking bay detector."
	TriggerReasonEnumTypeEVDeparted TriggerReasonEnumType = "EVDeparted"
	// TriggerReasonEnumTypeEVDetected is "EVDetected": "EV detected. For
	// example: When an arriving EV triggers a parking bay detector."
	TriggerReasonEnumTypeEVDetected TriggerReasonEnumType = "EVDetected"
	// TriggerReasonEnumTypeRemoteStop is "RemoteStop": "A
	// RequestStopTransactionRequest has been sent."
	TriggerReasonEnumTypeRemoteStop TriggerReasonEnumType = "RemoteStop"
	// TriggerReasonEnumTypeRemoteStart is "RemoteStart": "A
	// RequestStartTransactionRequest has been sent."
	TriggerReasonEnumTypeRemoteStart TriggerReasonEnumType = "RemoteStart"
	// TriggerReasonEnumTypeAbnormalCondition is "AbnormalCondition": "An
	// Abnormal Error or Fault Condition has occurred."
	TriggerReasonEnumTypeAbnormalCondition TriggerReasonEnumType = "AbnormalCondition"
	// TriggerReasonEnumTypeSignedDataReceived is "SignedDataReceived":
	// "Signed data is received from the energy meter."
	TriggerReasonEnumTypeSignedDataReceived TriggerReasonEnumType = "SignedDataReceived"
	// TriggerReasonEnumTypeResetCommand is "ResetCommand": "CSMS sent a Reset
	// Charging Station command."
	TriggerReasonEnumTypeResetCommand TriggerReasonEnumType = "ResetCommand"
)

// IsValid reports whether the value is one of the [TriggerReasonEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.82.
func (t TriggerReasonEnumType) IsValid() bool {
	switch t {
	case TriggerReasonEnumTypeAuthorized,
		TriggerReasonEnumTypeCablePluggedIn,
		TriggerReasonEnumTypeChargingRateChanged,
		TriggerReasonEnumTypeChargingStateChanged,
		TriggerReasonEnumTypeDeauthorized,
		TriggerReasonEnumTypeEnergyLimitReached,
		TriggerReasonEnumTypeEVCommunicationLost,
		TriggerReasonEnumTypeEVConnectTimeout,
		TriggerReasonEnumTypeMeterValueClock,
		TriggerReasonEnumTypeMeterValuePeriodic,
		TriggerReasonEnumTypeTimeLimitReached,
		TriggerReasonEnumTypeTrigger,
		TriggerReasonEnumTypeUnlockCommand,
		TriggerReasonEnumTypeStopAuthorized,
		TriggerReasonEnumTypeEVDeparted,
		TriggerReasonEnumTypeEVDetected,
		TriggerReasonEnumTypeRemoteStop,
		TriggerReasonEnumTypeRemoteStart,
		TriggerReasonEnumTypeAbnormalCondition,
		TriggerReasonEnumTypeSignedDataReceived,
		TriggerReasonEnumTypeResetCommand:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TriggerReasonEnumType) String() string {
	return string(t)
}

// ParseTriggerReasonEnumType returns the [TriggerReasonEnumType] whose value
// is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.82. The match is case-sensitive and input is not trimmed. For
// example, ParseTriggerReasonEnumType("Authorized") returns
// TriggerReasonEnumTypeAuthorized, but
// ParseTriggerReasonEnumType("authorized") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TriggerReasonEnumType values of section 3.82.
func ParseTriggerReasonEnumType(
	input string,
) (TriggerReasonEnumType, error) {
	return parseEnum[TriggerReasonEnumType](
		input,
		"TriggerReasonEnumType",
		"Enumerations 3.82",
	)
}
