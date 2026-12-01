package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TransactionEventEnumType("")

// TransactionEventEnumType is the OCPP 2.0.1 enumeration
// TransactionEventEnumType.
//
// Part 2 says that TransactionEventEnumType is used by:
// transactionEvent:TransactionEventRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.80
// TransactionEventEnumType.
type TransactionEventEnumType string

// [TransactionEventEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.80.
const (
	// TransactionEventEnumTypeEnded is "Ended": "Last event of a transaction"
	TransactionEventEnumTypeEnded TransactionEventEnumType = "Ended"
	// TransactionEventEnumTypeStarted is "Started": "First event of a
	// transaction."
	TransactionEventEnumTypeStarted TransactionEventEnumType = "Started"
	// TransactionEventEnumTypeUpdated is "Updated": "Transaction event in
	// between 'Started' and 'Ended'."
	TransactionEventEnumTypeUpdated TransactionEventEnumType = "Updated"
)

// IsValid reports whether the value is one of the [TransactionEventEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.80.
func (t TransactionEventEnumType) IsValid() bool {
	switch t {
	case TransactionEventEnumTypeEnded,
		TransactionEventEnumTypeStarted,
		TransactionEventEnumTypeUpdated:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TransactionEventEnumType) String() string {
	return string(t)
}

// ParseTransactionEventEnumType returns the [TransactionEventEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.80. The match is case-sensitive and input is not
// trimmed. For example, ParseTransactionEventEnumType("Ended") returns
// TransactionEventEnumTypeEnded, but ParseTransactionEventEnumType("ended")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TransactionEventEnumType values of section 3.80.
func ParseTransactionEventEnumType(
	input string,
) (TransactionEventEnumType, error) {
	return parseEnum[TransactionEventEnumType](
		input,
		"TransactionEventEnumType",
		"Enumerations 3.80",
	)
}
