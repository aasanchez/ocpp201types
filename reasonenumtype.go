package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReasonEnumType("")

// ReasonEnumType is the OCPP 2.0.1 enumeration ReasonEnumType: "Reason for
// stopping a transaction."
//
// Part 2 says that ReasonEnumType is used by:
// transactionEvent:TransactionEventRequest.TransactionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.67
// ReasonEnumType.
type ReasonEnumType string

// [ReasonEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.67.
const (
	// ReasonEnumTypeDeAuthorized is "DeAuthorized": "The transaction was
	// stopped because of the authorization status in the response to a
	// transactionEventRequest."
	ReasonEnumTypeDeAuthorized ReasonEnumType = "DeAuthorized"
	// ReasonEnumTypeEmergencyStop is "EmergencyStop": "Emergency stop button
	// was used."
	ReasonEnumTypeEmergencyStop ReasonEnumType = "EmergencyStop"
	// ReasonEnumTypeEnergyLimitReached is "EnergyLimitReached": "EV charging
	// session reached a locally enforced maximum energy transfer limit"
	ReasonEnumTypeEnergyLimitReached ReasonEnumType = "EnergyLimitReached"
	// ReasonEnumTypeEVDisconnected is "EVDisconnected": "Disconnecting of
	// cable, vehicle moved away from inductive charge unit."
	ReasonEnumTypeEVDisconnected ReasonEnumType = "EVDisconnected"
	// ReasonEnumTypeGroundFault is "GroundFault": "A GroundFault has
	// occurred"
	ReasonEnumTypeGroundFault ReasonEnumType = "GroundFault"
	// ReasonEnumTypeImmediateReset is "ImmediateReset": "A Reset(Immediate)
	// command was received."
	ReasonEnumTypeImmediateReset ReasonEnumType = "ImmediateReset"
	// ReasonEnumTypeLocal is "Local": "Stopped locally on request of the EV
	// Driver at the Charging Station. This is a regular termination of a
	// transaction. Examples: presenting an IdToken tag, pressing a button to
	// stop."
	ReasonEnumTypeLocal ReasonEnumType = "Local"
	// ReasonEnumTypeLocalOutOfCredit is "LocalOutOfCredit": "A local credit
	// limit enforced through the Charging Station has been exceeded."
	ReasonEnumTypeLocalOutOfCredit ReasonEnumType = "LocalOutOfCredit"
	// ReasonEnumTypeMasterPass is "MasterPass": "The transaction was stopped
	// using a token with a MasterPassGroupId."
	ReasonEnumTypeMasterPass ReasonEnumType = "MasterPass"
	// ReasonEnumTypeOther is "Other": "Any other reason."
	ReasonEnumTypeOther ReasonEnumType = "Other"
	// ReasonEnumTypeOvercurrentFault is "OvercurrentFault": "A larger than
	// intended electric current has occurred"
	ReasonEnumTypeOvercurrentFault ReasonEnumType = "OvercurrentFault"
	// ReasonEnumTypePowerLoss is "PowerLoss": "Complete loss of power."
	ReasonEnumTypePowerLoss ReasonEnumType = "PowerLoss"
	// ReasonEnumTypePowerQuality is "PowerQuality": "Quality of power too
	// low, e.g. voltage too low/high, phase imbalance, etc."
	ReasonEnumTypePowerQuality ReasonEnumType = "PowerQuality"
	// ReasonEnumTypeReboot is "Reboot": "A locally initiated reset/reboot
	// occurred. (for instance watchdog kicked in)"
	ReasonEnumTypeReboot ReasonEnumType = "Reboot"
	// ReasonEnumTypeRemote is "Remote": "Stopped remotely on request of the
	// CSMS. This is a regular termination of a transaction. Examples:
	// termination using a smartphone app, exceeding a (non local) prepaid
	// credit."
	ReasonEnumTypeRemote ReasonEnumType = "Remote"
	// ReasonEnumTypeSOCLimitReached is "SOCLimitReached": "Electric vehicle
	// has reported reaching a locally enforced maximum battery State of
	// Charge (SOC)"
	ReasonEnumTypeSOCLimitReached ReasonEnumType = "SOCLimitReached"
	// ReasonEnumTypeStoppedByEV is "StoppedByEV": "The transaction was
	// stopped by the EV"
	ReasonEnumTypeStoppedByEV ReasonEnumType = "StoppedByEV"
	// ReasonEnumTypeTimeLimitReached is "TimeLimitReached": "EV charging
	// session reached a locally enforced time limit"
	ReasonEnumTypeTimeLimitReached ReasonEnumType = "TimeLimitReached"
	// ReasonEnumTypeTimeout is "Timeout": "EV not connected within timeout"
	ReasonEnumTypeTimeout ReasonEnumType = "Timeout"
)

// IsValid reports whether the value is one of the [ReasonEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.67.
func (r ReasonEnumType) IsValid() bool {
	switch r {
	case ReasonEnumTypeDeAuthorized,
		ReasonEnumTypeEmergencyStop,
		ReasonEnumTypeEnergyLimitReached,
		ReasonEnumTypeEVDisconnected,
		ReasonEnumTypeGroundFault,
		ReasonEnumTypeImmediateReset,
		ReasonEnumTypeLocal,
		ReasonEnumTypeLocalOutOfCredit,
		ReasonEnumTypeMasterPass,
		ReasonEnumTypeOther,
		ReasonEnumTypeOvercurrentFault,
		ReasonEnumTypePowerLoss,
		ReasonEnumTypePowerQuality,
		ReasonEnumTypeReboot,
		ReasonEnumTypeRemote,
		ReasonEnumTypeSOCLimitReached,
		ReasonEnumTypeStoppedByEV,
		ReasonEnumTypeTimeLimitReached,
		ReasonEnumTypeTimeout:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReasonEnumType) String() string {
	return string(r)
}

// ParseReasonEnumType returns the [ReasonEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.67. The match is case-sensitive and input is not trimmed. For example,
// ParseReasonEnumType("DeAuthorized") returns ReasonEnumTypeDeAuthorized, but
// ParseReasonEnumType("deauthorized") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReasonEnumType values of section 3.67.
func ParseReasonEnumType(
	input string,
) (ReasonEnumType, error) {
	return parseEnum[ReasonEnumType](
		input,
		"ReasonEnumType",
		"Enumerations 3.67",
	)
}
