package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*RelativeTimeIntervalType)(nil)

// RelativeTimeIntervalTypeFields holds the validated fields of a
// [RelativeTimeIntervalType] (section 2.37). Build each field with its own
// constructor; [NewRelativeTimeIntervalType] checks them.
type RelativeTimeIntervalTypeFields struct {
	// Start is start, integer, 1..1. Spec: "Required. Start of the
	// interval, in seconds from NOW."
	Start Integer
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// interval, in seconds." Set it to nil to leave the field absent.
	Duration *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// RelativeTimeIntervalType is the OCPP 2.0.1 class RelativeTimeIntervalType.
// Section 2.37 gives it no description; it is used by
// [SalesTariffEntryType].
//
// Fields: start (integer, 1..1), duration (integer, 0..1) and customData
// ([CustomDataType], 0..1).
//
// Do not compare two RelativeTimeIntervalType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.37
// RelativeTimeIntervalType.
type RelativeTimeIntervalType struct {
	start      Integer
	duration   *Integer
	customData *CustomDataType
}

// NewRelativeTimeIntervalType creates a new [RelativeTimeIntervalType] from
// validated fields (section 2.37). It cannot fail: section 2.37 states no
// rule beyond the field types, and every [Integer] value is valid.
func NewRelativeTimeIntervalType(
	fields RelativeTimeIntervalTypeFields,
) RelativeTimeIntervalType {
	return RelativeTimeIntervalType{
		start:      fields.Start,
		duration:   copyPointer(fields.Duration),
		customData: copyPointer(fields.CustomData),
	}
}

// Start returns start (section 2.37), in seconds from now.
func (r RelativeTimeIntervalType) Start() Integer {
	return r.start
}

// Duration returns a copy of duration (section 2.37), in seconds, or nil
// if the field is absent.
func (r RelativeTimeIntervalType) Duration() *Integer {
	return copyPointer(r.duration)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (r RelativeTimeIntervalType) CustomData() *CustomDataType {
	return copyPointer(r.customData)
}

// String returns a text form of the [RelativeTimeIntervalType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	RelativeTimeIntervalType{start: 0, duration: 3600}
//
// The format may change between releases; do not parse it.
func (r RelativeTimeIntervalType) String() string {
	text := newClassText("RelativeTimeIntervalType")
	text.add("start", r.start.String())
	addOptional(text, durationField, r.duration)
	addOptional(text, "customData", r.customData)

	return text.String()
}
