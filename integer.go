package ocpp201types

import (
	"fmt"
	"math"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Integer)(nil)

const (
	// decimalBase is the base-10 radix for string formatting.
	decimalBase = 10
	// integerMin and integerMax are the range of a 32 bit integer with 1
	// sign bit (section 2.1.4).
	integerMin = math.MinInt32
	integerMax = math.MaxInt32
	// integerType is the spec name of the datatype integer.
	integerType = "integer"
	// integerRule is the rule of Table 1 for the datatype integer that a
	// value can break: its size.
	integerRule = "32 bit (31 bit resolution, 1 sign bit)"
)

// Integer is the OCPP 2.0.1 primitive datatype integer. Table 1 says: "32
// bit (31 bit resolution, 1 sign bit)". Integer stores the value as an
// int32, so it holds -2147483648 to 2147483647.
//
// Table 1 also says: "No leading 0's", "No plus sign". Those rules are
// about the text of the value in a message, so the OCPP-J library checks
// them when it reads JSON. An Integer holds a number, which has no text.
//
// Integer itself allows negative values. A field with a stricter rule in
// the spec checks that rule where the field is built.
//
// Two Integer values are equal with == when they hold the same number. The
// zero value of Integer is the number 0.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes.
type Integer struct {
	value int32
}

// NewInteger creates an [Integer] from an int.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if:
//   - the value is outside the 32 bit range, -2147483648 to 2147483647
//     (section 2.1.4).
//
// The check prevents a value of type int from wrapping around silently when
// it is stored as int32. On a 32-bit platform (GOARCH=386 or arm), int has
// 32 bits, so every int is in range and NewInteger never returns an error.
// A value of type int64, for example from JSON or a database, can then be
// cut when you convert it to int. Check its range before the conversion,
// for example with math.MinInt32 and math.MaxInt32.
func NewInteger(value int) (Integer, error) {
	if value < integerMin || value > integerMax {
		return Integer{}, invalidValue(
			"",
			integerType,
			strconv.Itoa(value),
			integerRule,
			primitiveSection,
		)
	}

	return Integer{value: int32(value)}, nil
}

// Value returns the number as an int32.
func (i Integer) Value() int32 {
	return i.value
}

// String implements the [fmt.Stringer] interface, returning the number in
// base 10, for example "1234" or "-1234".
func (i Integer) String() string {
	return strconv.FormatInt(int64(i.value), decimalBase)
}
