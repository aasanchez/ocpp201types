//go:build !functional && !integration

package ocpp201types_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	types "github.com/evcorehq/ocpp201types"
)

// The maximum lengths of the string types (Part 2, Generic, section 2.1.4,
// Table 1: string[0..n]).
const (
	string8Length     = 8
	string16Length    = 16
	string20Length    = 20
	string25Length    = 25
	string32Length    = 32
	string50Length    = 50
	string64Length    = 64
	string128Length   = 128
	string255Length   = 255
	string500Length   = 500
	string512Length   = 512
	string800Length   = 800
	string1000Length  = 1000
	string2500Length  = 2500
	string5500Length  = 5500
	string5600Length  = 5600
	string10000Length = 10000
)

// The seeds that every string fuzz test starts from, with a string of the
// maximum length and one that is one character longer.
const (
	seedLetter      = "x"
	seedShort       = "a"
	seedWord        = "validstring"
	seedMultiByte   = "ñandú €"
	seedControlChar = "\x00hidden"
	seedInvalidUTF8 = "\xff\xfe"
)

// text is the method set that the string and identifierString types share.
type text interface {
	comparable
	Value() string
	String() string
}

func FuzzString8(f *testing.F) {
	fuzzString(f, string8Length, types.NewString8)
}

func FuzzString16(f *testing.F) {
	fuzzString(f, string16Length, types.NewString16)
}

func FuzzString20(f *testing.F) {
	fuzzString(f, string20Length, types.NewString20)
}

func FuzzString25(f *testing.F) {
	fuzzString(f, string25Length, types.NewString25)
}

func FuzzString32(f *testing.F) {
	fuzzString(f, string32Length, types.NewString32)
}

func FuzzString50(f *testing.F) {
	fuzzString(f, string50Length, types.NewString50)
}

func FuzzString64(f *testing.F) {
	fuzzString(f, string64Length, types.NewString64)
}

func FuzzString128(f *testing.F) {
	fuzzString(f, string128Length, types.NewString128)
}

func FuzzString255(f *testing.F) {
	fuzzString(f, string255Length, types.NewString255)
}

func FuzzString500(f *testing.F) {
	fuzzString(f, string500Length, types.NewString500)
}

func FuzzString512(f *testing.F) {
	fuzzString(f, string512Length, types.NewString512)
}

func FuzzString800(f *testing.F) {
	fuzzString(f, string800Length, types.NewString800)
}

func FuzzString1000(f *testing.F) {
	fuzzString(f, string1000Length, types.NewString1000)
}

func FuzzString2500(f *testing.F) {
	fuzzString(f, string2500Length, types.NewString2500)
}

func FuzzString5500(f *testing.F) {
	fuzzString(f, string5500Length, types.NewString5500)
}

func FuzzString5600(f *testing.F) {
	fuzzString(f, string5600Length, types.NewString5600)
}

func FuzzString10000(f *testing.F) {
	fuzzString(f, string10000Length, types.NewString10000)
}

// fuzzString fuzzes the constructor build of a string type whose maximum
// length is maxLength characters. It accepts input exactly when input is
// valid UTF-8 ("The characters defined in the UTF-8 character set are
// allowed to be used") of at most maxLength characters.
func fuzzString[T text](
	f *testing.F,
	maxLength int,
	build func(string) (T, error),
) {
	f.Helper()

	maxText := strings.Repeat(seedLetter, maxLength)

	f.Add("")
	f.Add(seedShort)
	f.Add(seedWord)
	f.Add(seedMultiByte)
	f.Add(maxText)
	f.Add(maxText + seedLetter)
	f.Add(seedControlChar)
	f.Add(seedInvalidUTF8)

	f.Fuzz(func(t *testing.T, input string) {
		skipLarge(t, input)

		value, err := build(input)
		checkText(t, input, value, err, func(input string) bool {
			return utf8.ValidString(input) &&
				utf8.RuneCountInString(input) <= maxLength
		})
	})
}

// checkText checks the result of a string or identifierString constructor
// for input: an error exactly when isValid reports false, and on success a
// value that returns input unchanged.
func checkText[T text](
	t *testing.T,
	input string,
	value T,
	err error,
	isValid func(string) bool,
) {
	t.Helper()

	if err != nil {
		checkRejected(t, value, err, isLengthOrCharsetError)
	}

	if (err == nil) != isValid(input) {
		t.Fatalf("input %q: error = %v, valid = %t", input, err,
			isValid(input))
	}

	if err != nil {
		return
	}

	if value.Value() != input || value.String() != input {
		t.Fatalf("Value() = %q, String() = %q, want %q",
			value.Value(), value.String(), input)
	}
}
