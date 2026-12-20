//go:build !functional && !integration

package ocpp201types

import (
	"errors"
	"strings"
	"testing"
)

const (
	// testNotUTF8 is a byte that is not valid UTF-8.
	testNotUTF8 = "\xff"
	// testTwoByteChar is one character of two bytes in UTF-8. The tests use
	// it to check that a length counts characters, not bytes.
	testTwoByteChar = "é"
	// testIdentifierChars holds every symbol of the identifierString
	// character set, a letter of each case and a digit.
	testIdentifierChars = "aZ9*-_=:+|@."
	// testSample is a valid string with characters of two bytes.
	testSample = "Año ñu"
	// byteValues is the number of values of a byte.
	byteValues = 256
)

// stringCase is one string[0..n] or identifierString[0..n] type: its spec
// name, its maximum length and a function that calls its constructor and
// returns Value, String and the error.
type stringCase struct {
	ocppType string
	maxLen   int
	build    func(input string) (value, text string, err error)
}

// textValue is a string type of this package.
type textValue interface {
	Value() string
	String() string
}

// caseOf returns the stringCase of a type with the constructor newValue.
func caseOf[T textValue](
	ocppType string,
	maxLen int,
	newValue func(string) (T, error),
) stringCase {
	return stringCase{
		ocppType: ocppType,
		maxLen:   maxLen,
		build: func(input string) (string, string, error) {
			value, err := newValue(input)

			return value.Value(), value.String(), err
		},
	}
}

// identifierCase is one identifierString[0..n] type, as stringCase, with a
// function that builds two values and calls Equal.
type identifierCase struct {
	stringCase

	equal func(first, second string) (bool, error)
}

// identifierCaseOf returns the identifierCase of a type with the
// constructor newValue.
func identifierCaseOf[T interface {
	textValue
	Equal(other T) bool
}](
	ocppType string,
	maxLen int,
	newValue func(string) (T, error),
) identifierCase {
	return identifierCase{
		stringCase: caseOf(ocppType, maxLen, newValue),
		equal: func(first, second string) (bool, error) {
			firstValue, firstErr := newValue(first)
			secondValue, secondErr := newValue(second)

			return firstValue.Equal(secondValue),
				errors.Join(firstErr, secondErr)
		},
	}
}

// stringCases returns one case for each string[0..n] type.
func stringCases() []stringCase {
	return []stringCase{
		caseOf("string[0..8]", string8Max, NewString8),
		caseOf("string[0..16]", string16Max, NewString16),
		caseOf("string[0..20]", string20Max, NewString20),
		caseOf("string[0..25]", string25Max, NewString25),
		caseOf("string[0..32]", string32Max, NewString32),
		caseOf("string[0..50]", string50Max, NewString50),
		caseOf("string[0..64]", string64Max, NewString64),
		caseOf("string[0..128]", string128Max, NewString128),
		caseOf("string[0..255]", string255Max, NewString255),
		caseOf("string[0..500]", string500Max, NewString500),
		caseOf("string[0..512]", string512Max, NewString512),
		caseOf("string[0..800]", string800Max, NewString800),
		caseOf("string[0..1000]", string1000Max, NewString1000),
		caseOf("string[0..2500]", string2500Max, NewString2500),
		caseOf("string[0..5500]", string5500Max, NewString5500),
		caseOf("string[0..5600]", string5600Max, NewString5600),
		caseOf("string[0..10000]", string10000Max, NewString10000),
	}
}

// identifierCases returns one case for each identifierString[0..n] type.
func identifierCases() []identifierCase {
	return []identifierCase{
		identifierCaseOf(
			"identifierString[0..6]",
			identifierString6Max,
			NewIdentifierString6,
		),
		identifierCaseOf(
			"identifierString[0..20]",
			identifierString20Max,
			NewIdentifierString20,
		),
		identifierCaseOf(
			"identifierString[0..32]",
			identifierString32Max,
			NewIdentifierString32,
		),
		identifierCaseOf(
			"identifierString[0..36]",
			identifierString36Max,
			NewIdentifierString36,
		),
		identifierCaseOf(
			"identifierString[0..40]",
			identifierString40Max,
			NewIdentifierString40,
		),
		identifierCaseOf(
			"identifierString[0..50]",
			identifierString50Max,
			NewIdentifierString50,
		),
		identifierCaseOf(
			"identifierString[0..128]",
			identifierString128Max,
			NewIdentifierString128,
		),
	}
}

// requireNoError fails the test if err is not nil.
func requireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}
}

// requireAccepted fails the test unless test accepts input and returns it
// from Value and String.
func requireAccepted(t *testing.T, test stringCase, input string) {
	t.Helper()

	value, text, err := test.build(input)
	requireNoError(t, err)

	if value != input || text != input {
		t.Errorf("%s: Value() = %q, String() = %q, want %q",
			test.ocppType, value, text, input)
	}
}

// requireRejected fails the test unless test rejects input with one
// *ValidationError for each rule of rules, in order, and returns the zero
// value.
func requireRejected(
	t *testing.T,
	test stringCase,
	input string,
	rules ...string,
) {
	t.Helper()

	value, _, err := test.build(input)
	if value != "" {
		t.Errorf("%s: Value() = %q on error, want empty",
			test.ocppType, value)
	}

	found := ValidationErrors(err)
	if len(found) != len(rules) {
		t.Fatalf("%s: %d errors, want %d: %v",
			test.ocppType, len(found), len(rules), err)
	}

	for index, rule := range rules {
		want := ValidationError{
			Field:   "",
			Type:    test.ocppType,
			Value:   input,
			Rule:    rule,
			Section: primitiveSection,
			Err:     ErrInvalidValue,
		}
		if *found[index] != want {
			t.Errorf("%s: error %d = %#v, want %#v",
				test.ocppType, index, *found[index], want)
		}
	}

	if !errors.Is(err, ErrInvalidValue) || errors.Is(err, ErrEmptyValue) {
		t.Errorf("%s: error %v must wrap only ErrInvalidValue",
			test.ocppType, err)
	}
}

func TestNewString_Valid(t *testing.T) {
	t.Parallel()

	for _, test := range stringCases() {
		t.Run(test.ocppType, func(t *testing.T) {
			t.Parallel()

			requireAccepted(t, test, "")
			requireAccepted(t, test, testSample)
			requireAccepted(
				t,
				test,
				strings.Repeat(testTwoByteChar, test.maxLen),
			)
		})
	}
}

func TestNewString_Invalid(t *testing.T) {
	t.Parallel()

	for _, test := range stringCases() {
		t.Run(test.ocppType, func(t *testing.T) {
			t.Parallel()

			tooLong := strings.Repeat(testTwoByteChar, test.maxLen+oneItem)
			lengthLimit := lengthRule(test.ocppType, test.maxLen)

			requireRejected(t, test, tooLong, lengthLimit)
			requireRejected(t, test, testNotUTF8, stringRule)
			requireRejected(
				t,
				test,
				strings.Repeat("a", test.maxLen)+testNotUTF8,
				lengthLimit,
				stringRule,
			)
		})
	}
}

func TestNewIdentifierString_Valid(t *testing.T) {
	t.Parallel()

	for _, test := range identifierCases() {
		t.Run(test.ocppType, func(t *testing.T) {
			t.Parallel()

			atMax := strings.Repeat(testIdentifierChars, test.maxLen)
			atMax = atMax[:test.maxLen]

			requireAccepted(t, test.stringCase, "")
			requireAccepted(t, test.stringCase, atMax)
		})
	}
}

func TestNewIdentifierString_Invalid(t *testing.T) {
	t.Parallel()

	for _, test := range identifierCases() {
		t.Run(test.ocppType, func(t *testing.T) {
			t.Parallel()

			lengthLimit := lengthRule(test.ocppType, test.maxLen)

			requireRejected(
				t,
				test.stringCase,
				strings.Repeat("a", test.maxLen+oneItem),
				lengthLimit,
			)

			for _, input := range []string{
				" ", "a b", testTwoByteChar, testNotUTF8, "#", "/", "\x00",
			} {
				requireRejected(
					t,
					test.stringCase,
					input,
					identifierStringRule,
				)
			}

			requireRejected(
				t,
				test.stringCase,
				strings.Repeat(testTwoByteChar, test.maxLen+oneItem),
				lengthLimit,
				identifierStringRule,
			)
		})
	}
}

func TestIdentifierString_Equal(t *testing.T) {
	t.Parallel()

	pairs := []struct {
		first, second string
		want          bool
	}{
		{first: "xyz", second: "XYZ", want: true},
		{first: "", second: "", want: true},
		{first: "xyz", second: "xyw", want: false},
	}

	for _, test := range identifierCases() {
		for _, pair := range pairs {
			got, err := test.equal(pair.first, pair.second)
			requireNoError(t, err)

			if got != pair.want {
				t.Errorf("%s: Equal(%q, %q) = %t, want %t",
					test.ocppType, pair.first, pair.second, got, pair.want)
			}
		}
	}
}

func TestIsIdentifierChar(t *testing.T) {
	t.Parallel()

	for char := range byteValues {
		want := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9' ||
			strings.ContainsRune(identifierStringSymbols, rune(char))

		if got := isIdentifierChar(byte(char)); got != want {
			t.Errorf("isIdentifierChar(%q) = %t, want %t",
				rune(char), got, want)
		}
	}
}
