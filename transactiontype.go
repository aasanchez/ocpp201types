package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TransactionType)(nil)

// TransactionTypeFields holds the validated fields of a [TransactionType]
// (section 2.48). Build each field with its own constructor;
// [NewTransactionType] checks them.
type TransactionTypeFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. This contains the Id of the transaction."
	TransactionId IdentifierString36
	// ChargingState is chargingState, [ChargingStateEnumType], 0..1
	// (section 3.16). Spec: "Optional. Current charging state, is required
	// when state has changed." Set it to nil to leave the field absent.
	ChargingState *ChargingStateEnumType
	// TimeSpentCharging is timeSpentCharging, integer, 0..1. Spec:
	// "Optional. Contains the total time that energy flowed from EVSE to EV
	// during the transaction (in seconds). Note that timeSpentCharging is
	// smaller or equal to the duration of the transaction." Set it to nil
	// to leave the field absent.
	TimeSpentCharging *Integer
	// StoppedReason is stoppedReason, [ReasonEnumType], 0..1 (section
	// 3.67). Spec: "Optional. The stoppedReason is the reason/event that
	// initiated the process of stopping the transaction. It will normally
	// be the user stopping authorization via card (Local or MasterPass) or
	// app (Remote), but it can also be CSMS revoking authorization
	// (DeAuthorized), or disconnecting the EV when TxStopPoint =
	// EVConnected (EVDisconnected). Most other reasons are related to
	// technical faults or energy limitations. MAY only be omitted when
	// stoppedReason is "Local"" Set it to nil to leave the field absent.
	StoppedReason *ReasonEnumType
	// RemoteStartId is remoteStartId, integer, 0..1. Spec: "Optional. The
	// ID given to remote start request (RequestStartTransactionRequest.
	// This enables to CSMS to match the started transaction to the given
	// start request." Set it to nil to leave the field absent.
	RemoteStartId *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TransactionType is the OCPP 2.0.1 class TransactionType. Section 2.48
// gives it no description; it is used by TransactionEventRequest.
//
// Fields: transactionId (identifierString[0..36], 1..1), chargingState
// ([ChargingStateEnumType], 0..1), timeSpentCharging (integer, 0..1),
// stoppedReason ([ReasonEnumType], 0..1), remoteStartId (integer, 0..1)
// and customData ([CustomDataType], 0..1).
//
// Not checked, because a type cannot know them: whether the charging state
// has changed, the duration of the transaction, and the event that stopped
// it. The sentence on stoppedReason ("MAY only be omitted when
// stoppedReason is "Local"") refers to the field itself, so it states no
// rule that a type can check.
//
// Do not compare two TransactionType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.48
// TransactionType.
type TransactionType struct {
	transactionId     IdentifierString36
	chargingState     *ChargingStateEnumType
	timeSpentCharging *Integer
	stoppedReason     *ReasonEnumType
	remoteStartId     *Integer
	customData        *CustomDataType
}

// NewTransactionType creates a new [TransactionType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingState, when set, is a [ChargingStateEnumType] value (section
//     3.16).
//   - StoppedReason, when set, is a [ReasonEnumType] value (section 3.67).
//
// An empty value wraps [ErrEmptyValue]; any other value that is not in the
// enumeration wraps [ErrInvalidValue].
func NewTransactionType(fields TransactionTypeFields) (TransactionType, error) {
	err := errors.Join(
		optionalEnum(
			"chargingState",
			"ChargingStateEnumType",
			fields.ChargingState,
			"Enumerations 3.16",
		),
		optionalEnum(
			"stoppedReason",
			"ReasonEnumType",
			fields.StoppedReason,
			"Enumerations 3.67",
		),
	)
	if err != nil {
		return TransactionType{}, err
	}

	return TransactionType{
		transactionId:     fields.TransactionId,
		chargingState:     copyPointer(fields.ChargingState),
		timeSpentCharging: copyPointer(fields.TimeSpentCharging),
		stoppedReason:     copyPointer(fields.StoppedReason),
		remoteStartId:     copyPointer(fields.RemoteStartId),
		customData:        copyPointer(fields.CustomData),
	}, nil
}

// TransactionId returns transactionId (section 2.48).
func (t TransactionType) TransactionId() IdentifierString36 {
	return t.transactionId
}

// ChargingState returns a copy of chargingState (section 2.48), or nil if
// the field is absent.
func (t TransactionType) ChargingState() *ChargingStateEnumType {
	return copyPointer(t.chargingState)
}

// TimeSpentCharging returns a copy of timeSpentCharging (section 2.48), or
// nil if the field is absent.
func (t TransactionType) TimeSpentCharging() *Integer {
	return copyPointer(t.timeSpentCharging)
}

// StoppedReason returns a copy of stoppedReason (section 2.48), or nil if
// the field is absent.
func (t TransactionType) StoppedReason() *ReasonEnumType {
	return copyPointer(t.stoppedReason)
}

// RemoteStartId returns a copy of remoteStartId (section 2.48), or nil if
// the field is absent.
func (t TransactionType) RemoteStartId() *Integer {
	return copyPointer(t.remoteStartId)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TransactionType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TransactionType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	TransactionType{transactionId: TX-0001, chargingState: Charging}
//
// The format may change between releases; do not parse it.
func (t TransactionType) String() string {
	text := newClassText("TransactionType")
	text.add("transactionId", t.transactionId.String())
	addOptional(text, "chargingState", t.chargingState)
	addOptional(text, "timeSpentCharging", t.timeSpentCharging)
	addOptional(text, "stoppedReason", t.stoppedReason)
	addOptional(text, "remoteStartId", t.remoteStartId)
	addOptional(text, "customData", t.customData)

	return text.String()
}
