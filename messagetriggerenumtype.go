package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageTriggerEnumType("")

// MessageTriggerEnumType is the OCPP 2.0.1 enumeration
// MessageTriggerEnumType: "Type of request to be triggered by trigger
// messages."
//
// Part 2 says that MessageTriggerEnumType is used by:
// triggerMessage:TriggerMessageRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.54
// MessageTriggerEnumType.
type MessageTriggerEnumType string

// [MessageTriggerEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.54.
const (
	// MessageTriggerEnumTypeBootNotification is "BootNotification": "To
	// trigger BootNotification."
	MessageTriggerEnumTypeBootNotification MessageTriggerEnumType = "BootNotification"
	// MessageTriggerEnumTypeLogStatusNotification is "LogStatusNotification":
	// "To trigger LogStatusNotification."
	MessageTriggerEnumTypeLogStatusNotification MessageTriggerEnumType = "LogStatusNotification"
	// MessageTriggerEnumTypeFirmwareStatusNotification is
	// "FirmwareStatusNotification": "To trigger FirmwareStatusNotification."
	MessageTriggerEnumTypeFirmwareStatusNotification MessageTriggerEnumType = "FirmwareStatusNotification"
	// MessageTriggerEnumTypeHeartbeat is "Heartbeat": "To trigger Heartbeat."
	MessageTriggerEnumTypeHeartbeat MessageTriggerEnumType = "Heartbeat"
	// MessageTriggerEnumTypeMeterValues is "MeterValues": "To trigger
	// MeterValues."
	MessageTriggerEnumTypeMeterValues MessageTriggerEnumType = "MeterValues"
	// MessageTriggerEnumTypeSignChargingStationCertificate is
	// "SignChargingStationCertificate": "To trigger a SignCertificate with
	// certificateType: ChargingStationCertificate."
	MessageTriggerEnumTypeSignChargingStationCertificate MessageTriggerEnumType = "SignChargingStationCertificate"
	// MessageTriggerEnumTypeSignV2GCertificate is "SignV2GCertificate": "To
	// trigger a SignCertificate with certificateType: V2GCertificate"
	MessageTriggerEnumTypeSignV2GCertificate MessageTriggerEnumType = "SignV2GCertificate"
	// MessageTriggerEnumTypeStatusNotification is "StatusNotification": "To
	// trigger StatusNotification."
	MessageTriggerEnumTypeStatusNotification MessageTriggerEnumType = "StatusNotification"
	// MessageTriggerEnumTypeTransactionEvent is "TransactionEvent": "To
	// trigger TransactionEvent."
	MessageTriggerEnumTypeTransactionEvent MessageTriggerEnumType = "TransactionEvent"
	// MessageTriggerEnumTypeSignCombinedCertificate is
	// "SignCombinedCertificate": "To trigger a SignCertificate with
	// certificateType: ChargingStationCertificate AND V2GCertificate"
	MessageTriggerEnumTypeSignCombinedCertificate MessageTriggerEnumType = "SignCombinedCertificate"
	// MessageTriggerEnumTypePublishFirmwareStatusNotification is
	// "PublishFirmwareStatusNotification": "To trigger
	// PublishFirmwareStatusNotification."
	MessageTriggerEnumTypePublishFirmwareStatusNotification MessageTriggerEnumType = "PublishFirmwareStatusNotification"
)

// IsValid reports whether the value is one of the [MessageTriggerEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.54.
func (m MessageTriggerEnumType) IsValid() bool {
	switch m {
	case MessageTriggerEnumTypeBootNotification,
		MessageTriggerEnumTypeLogStatusNotification,
		MessageTriggerEnumTypeFirmwareStatusNotification,
		MessageTriggerEnumTypeHeartbeat,
		MessageTriggerEnumTypeMeterValues,
		MessageTriggerEnumTypeSignChargingStationCertificate,
		MessageTriggerEnumTypeSignV2GCertificate,
		MessageTriggerEnumTypeStatusNotification,
		MessageTriggerEnumTypeTransactionEvent,
		MessageTriggerEnumTypeSignCombinedCertificate,
		MessageTriggerEnumTypePublishFirmwareStatusNotification:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageTriggerEnumType) String() string {
	return string(m)
}

// ParseMessageTriggerEnumType returns the [MessageTriggerEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.54. The match is case-sensitive and input is not
// trimmed. For example, ParseMessageTriggerEnumType("BootNotification")
// returns MessageTriggerEnumTypeBootNotification, but
// ParseMessageTriggerEnumType("bootnotification") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageTriggerEnumType values of section 3.54.
func ParseMessageTriggerEnumType(
	input string,
) (MessageTriggerEnumType, error) {
	return parseEnum[MessageTriggerEnumType](
		input,
		"MessageTriggerEnumType",
		"Enumerations 3.54",
	)
}
