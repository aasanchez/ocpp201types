package ocpp201types

import (
	"fmt"
	"strconv"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Decimal)(nil)

const (
	// decimalZero is the text form of the zero value of Decimal.
	decimalZero = "0"
	// decimalPoint separates the integer digits from the fraction digits.
	decimalPoint = "."
	// decimalMinus is the sign of a negative Decimal.
	decimalMinus = "-"
	// decimalPlus is the optional sign of a positive Decimal.
	decimalPlus = "+"
	// float64BitSize is the bit size used to format float64 values.
	float64BitSize = 64
	// float64Zero is the float64 value 0.
	float64Zero = 0.0
	// decimalType is the spec name of the datatype decimal.
	decimalType = "decimal"
	// decimalRule is the rule that the text given to NewDecimal must
	// follow.
	decimalRule = "decimal notation: an optional sign, then digits with " +
		"an optional decimal point and at least one digit"
)

// Decimal is the OCPP 2.0.1 primitive datatype decimal. Table 1 says:
// "For data being reported by the Charging Station, the full resolution of
// the source data must be preserved. The decimal sent towards the Charging
// Station SHALL NOT have more than six decimal places."
//
// Decimal stores the exact base-10 value, not a binary float64, so it keeps
// the full resolution of the source data. 8.1 stays 8.1, and the number of
// fraction digits is always exact. Decimal keeps the value in a canonical
// form: no leading zeros in the integer part, no trailing zeros in the
// fraction, and no minus sign on zero. Two Decimal values are equal with ==
// when they hold the same number.
//
// The limit of six decimal places applies only to a decimal "sent towards
// the Charging Station", so it depends on the direction of the message, not
// on the value. Decimal does not check it. The message library checks it,
// for example with [Decimal.FractionDigits].
//
// The zero value of Decimal is the number 0.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes.
type Decimal struct {
	value string
}

// NewDecimal creates a [Decimal] from its text in decimal notation, for
// example "8.1", "-0.5" or "32". The text has an optional sign ("+" or
// "-"), then digits with an optional decimal point. It must hold at least
// one digit, before or after the point, so "5." and ".5" are valid.
// Exponents ("1e3"), spaces, NaN and infinity are not decimal notation.
//
// Build a Decimal from the text of the value as it was sent, so that no
// digit is lost. For a float64 that your application computed, format it
// first, for example with strconv.FormatFloat(value, 'f', -1, 64).
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if the text is empty.
//   - [ErrInvalidValue] if the text is not decimal notation, as described
//     above.
//
// The error has an empty Section, because no section of Part 2 defines the
// notation of decimal, and its Rule starts with "decimal notation: ".
//
// NewDecimal checks no range and no number of fraction digits: Table 1
// states no range, and its limit of six decimal places depends on the
// direction of the message (see [Decimal]).
func NewDecimal(value string) (Decimal, error) {
	if value == "" {
		return Decimal{}, emptyValue("", decimalType, decimalRule, "")
	}

	decimal, ok := parseDecimal(value)
	if !ok {
		return Decimal{}, invalidValue(
			"",
			decimalType,
			value,
			decimalRule,
			"",
		)
	}

	return decimal, nil
}

// parseDecimal reads decimal notation and returns the canonical [Decimal].
// It reports false if the text is not decimal notation.
func parseDecimal(text string) (Decimal, bool) {
	unsigned, negative := cutSign(text)

	integerPart, fractionPart, _ := strings.Cut(unsigned, decimalPoint)

	if integerPart == "" && fractionPart == "" {
		return Decimal{value: ""}, false
	}

	if !isDigits(integerPart) || !isDigits(fractionPart) {
		return Decimal{value: ""}, false
	}

	canonical := canonicalUnsigned(integerPart, fractionPart)
	if canonical == decimalZero {
		return Decimal{value: ""}, true
	}

	if negative {
		canonical = decimalMinus + canonical
	}

	return Decimal{value: canonical}, true
}

// cutSign returns text without its leading "-" or "+", and reports whether
// the sign was "-".
func cutSign(text string) (string, bool) {
	if unsigned, found := strings.CutPrefix(text, decimalMinus); found {
		return unsigned, true
	}

	unsigned, _ := strings.CutPrefix(text, decimalPlus)

	return unsigned, false
}

// canonicalUnsigned returns the digits without leading zeros in the integer
// part and trailing zeros in the fraction part, and with no decimal point
// when the fraction is zero. Zero is "0".
func canonicalUnsigned(integerPart, fractionPart string) string {
	integerPart = strings.TrimLeft(integerPart, decimalZero)
	fractionPart = strings.TrimRight(fractionPart, decimalZero)

	if integerPart == "" {
		integerPart = decimalZero
	}

	if fractionPart == "" {
		return integerPart
	}

	return integerPart + decimalPoint + fractionPart
}

// isDigits reports whether text holds only the ASCII digits 0 to 9. It
// returns true for an empty text.
func isDigits(text string) bool {
	for _, char := range text {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

// FractionDigits returns the number of digits after the decimal point,
// without trailing zeros. For example, 8.1 and 8.10 have 1 fraction digit,
// and 32 has 0.
func (d Decimal) FractionDigits() int {
	_, fraction, _ := strings.Cut(d.value, decimalPoint)

	return len(fraction)
}

// Float64 returns the float64 nearest to the value. A float64 cannot hold
// every decimal value exactly, so use String when the exact value matters.
//
// Float64 never changes the value silently. It returns a [*ValidationError]
// wrapping [ErrInvalidValue] when the value is outside the float64 range:
// too large (the result would be positive or negative infinity) or so close
// to zero that the result would be 0.
func (d Decimal) Float64() (float64, error) {
	value, err := strconv.ParseFloat(d.String(), float64BitSize)
	if err != nil || (value == float64Zero && d.value != "") {
		return float64Zero, invalidValue(
			"",
			decimalType,
			d.String(),
			"package limit: the value is outside the float64 range",
			"",
		)
	}

	return value, nil
}

// String implements the [fmt.Stringer] interface, returning the exact value
// in canonical decimal notation, for example "8.1", "-0.5" or "32".
func (d Decimal) String() string {
	if d.value == "" {
		return decimalZero
	}

	return d.value
}
