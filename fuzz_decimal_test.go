//go:build !functional && !integration

package ocpp201types_test

import (
	"regexp"
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

// decimalNotation is the decimal notation that NewDecimal accepts: an
// optional sign, then digits with an optional decimal point and at least
// one digit. It is written as a regular expression, so the fuzzer checks
// the hand-written parser against an independent rule.
var decimalNotation = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)$`)

func FuzzDecimal(f *testing.F) {
	f.Add("0")
	f.Add("8.1")
	f.Add("8.10")
	f.Add("-0.5")
	f.Add("+6")
	f.Add(".5")
	f.Add("5.")
	f.Add("")
	f.Add("-")
	f.Add("1e3")
	f.Add("NaN")

	f.Fuzz(func(t *testing.T, text string) {
		skipLarge(t, text)

		valid := decimalNotation.MatchString(text)

		decimal, err := types.NewDecimal(text)
		if err != nil {
			checkRejected(t, decimal, err, isExpectedError)

			if valid {
				t.Fatalf("NewDecimal(%q) rejected decimal notation: %v",
					text, err)
			}

			return
		}

		if !valid {
			t.Fatalf("NewDecimal(%q) accepted text that is not decimal "+
				"notation", text)
		}

		checkDecimalReadBack(t, text, decimal)
	})
}

// checkDecimalReadBack checks that the canonical text of decimal reads back
// as the same Decimal.
func checkDecimalReadBack(t *testing.T, text string, decimal types.Decimal) {
	t.Helper()

	again, err := types.NewDecimal(decimal.String())
	if err != nil {
		t.Fatalf("NewDecimal(%q) rejected its own String() %q: %v",
			text, decimal.String(), err)
	}

	if again != decimal {
		t.Fatalf("NewDecimal(%q) = %v, read back as %v",
			text, decimal, again)
	}
}
