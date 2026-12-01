package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReadingContextEnumType("")

// ReadingContextEnumType is the OCPP 2.0.1 enumeration
// ReadingContextEnumType: "Values of the context field."
//
// Part 2 says that ReadingContextEnumType is used by:
// Common:SampledValueType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.66
// ReadingContextEnumType.
type ReadingContextEnumType string

// [ReadingContextEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part
// 2, Enumerations, section 3.66.
const (
	// ReadingContextEnumTypeInterruptionBegin is "Interruption.Begin": "Value
	// taken at start of interruption."
	ReadingContextEnumTypeInterruptionBegin ReadingContextEnumType = "Interruption.Begin"
	// ReadingContextEnumTypeInterruptionEnd is "Interruption.End": "Value
	// taken when resuming after interruption."
	ReadingContextEnumTypeInterruptionEnd ReadingContextEnumType = "Interruption.End"
	// ReadingContextEnumTypeOther is "Other": "Value for any other
	// situations."
	ReadingContextEnumTypeOther ReadingContextEnumType = "Other"
	// ReadingContextEnumTypeSampleClock is "Sample.Clock": "Value taken at
	// clock aligned interval."
	ReadingContextEnumTypeSampleClock ReadingContextEnumType = "Sample.Clock"
	// ReadingContextEnumTypeSamplePeriodic is "Sample.Periodic": "Value taken
	// as periodic sample relative to start time of transaction."
	ReadingContextEnumTypeSamplePeriodic ReadingContextEnumType = "Sample.Periodic"
	// ReadingContextEnumTypeTransactionBegin is "Transaction.Begin": "Value
	// taken at start of transaction."
	ReadingContextEnumTypeTransactionBegin ReadingContextEnumType = "Transaction.Begin"
	// ReadingContextEnumTypeTransactionEnd is "Transaction.End": "Value taken
	// at end of transaction."
	ReadingContextEnumTypeTransactionEnd ReadingContextEnumType = "Transaction.End"
	// ReadingContextEnumTypeTrigger is "Trigger": "Value taken in response to
	// TriggerMessageRequest."
	ReadingContextEnumTypeTrigger ReadingContextEnumType = "Trigger"
)

// IsValid reports whether the value is one of the [ReadingContextEnumType]
// values in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.66.
func (r ReadingContextEnumType) IsValid() bool {
	switch r {
	case ReadingContextEnumTypeInterruptionBegin,
		ReadingContextEnumTypeInterruptionEnd,
		ReadingContextEnumTypeOther,
		ReadingContextEnumTypeSampleClock,
		ReadingContextEnumTypeSamplePeriodic,
		ReadingContextEnumTypeTransactionBegin,
		ReadingContextEnumTypeTransactionEnd,
		ReadingContextEnumTypeTrigger:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReadingContextEnumType) String() string {
	return string(r)
}

// ParseReadingContextEnumType returns the [ReadingContextEnumType] whose
// value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.66. The match is case-sensitive and input is not
// trimmed. For example, ParseReadingContextEnumType("Interruption.Begin")
// returns ReadingContextEnumTypeInterruptionBegin, but
// ParseReadingContextEnumType("interruption.begin") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReadingContextEnumType values of section 3.66.
func ParseReadingContextEnumType(
	input string,
) (ReadingContextEnumType, error) {
	return parseEnum[ReadingContextEnumType](
		input,
		"ReadingContextEnumType",
		"Enumerations 3.66",
	)
}
