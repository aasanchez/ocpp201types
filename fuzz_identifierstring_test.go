//go:build !functional && !integration

package ocpp201types_test

import (
	"strings"
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

// The maximum lengths of the identifierString types (Part 2, Generic,
// section 2.1.4, Table 1: identifierString[0..n]).
const (
	identifierString6Length   = 6
	identifierString20Length  = 20
	identifierString32Length  = 32
	identifierString36Length  = 36
	identifierString40Length  = 40
	identifierString50Length  = 50
	identifierString128Length = 128
)

// identifierSymbols are the characters of the identifierString character
// set that are not letters or digits (Table 1: "a-z, A-Z, 0-9, '*', '-',
// '_', '=', ':', '+', '|', '@', '.'").
const identifierSymbols = "*-_=:+|@."

// Seeds of the identifierString fuzz tests.
const (
	seedIdentifier = "RFID-ABC_1:2+3|4@5.6=7*"
	seedSpace      = "has space"
	seedSlash      = "a/b"
)

func FuzzIdentifierString6(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString6Length, types.NewIdentifierString6,
	)
}

func FuzzIdentifierString20(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString20Length, types.NewIdentifierString20,
	)
}

func FuzzIdentifierString32(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString32Length, types.NewIdentifierString32,
	)
}

func FuzzIdentifierString36(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString36Length, types.NewIdentifierString36,
	)
}

func FuzzIdentifierString40(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString40Length, types.NewIdentifierString40,
	)
}

func FuzzIdentifierString50(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString50Length, types.NewIdentifierString50,
	)
}

func FuzzIdentifierString128(f *testing.F) {
	fuzzIdentifierString(
		f, identifierString128Length, types.NewIdentifierString128,
	)
}

// fuzzIdentifierString fuzzes the constructor build of an identifierString
// type whose maximum length is maxLength. It accepts input exactly when
// every byte is in the identifierString character set and input has at
// most maxLength characters.
func fuzzIdentifierString[T text](
	f *testing.F,
	maxLength int,
	build func(string) (T, error),
) {
	f.Helper()

	maxText := strings.Repeat(seedLetter, maxLength)

	f.Add("")
	f.Add(seedShort)
	f.Add(seedIdentifier)
	f.Add(maxText)
	f.Add(maxText + seedLetter)
	f.Add(seedSpace)
	f.Add(seedSlash)
	f.Add(seedMultiByte)
	f.Add(seedInvalidUTF8)

	f.Fuzz(func(t *testing.T, input string) {
		skipLarge(t, input)

		value, err := build(input)
		checkText(t, input, value, err, func(input string) bool {
			return isIdentifier(input) && len(input) <= maxLength
		})
	})
}

// isIdentifier reports whether every byte of input is in the
// identifierString character set. It is the reference for the
// constructors, written apart from the package code.
func isIdentifier(input string) bool {
	for _, char := range []byte(input) {
		if !isIdentifierByte(char) {
			return false
		}
	}

	return true
}

// isIdentifierByte reports whether char is in the identifierString
// character set.
func isIdentifierByte(char byte) bool {
	isLetter := (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
	isDigit := char >= '0' && char <= '9'

	return isLetter || isDigit ||
		strings.ContainsRune(identifierSymbols, rune(char))
}

// asciiLower returns text with the letters A-Z changed to a-z and every
// other byte unchanged. It is the reference for identifierString Equal
// (section 2.1.4: "This is a case-insensitive dataType").
func asciiLower(text string) string {
	const caseOffset = 'a' - 'A'

	out := []byte(text)
	for index, char := range out {
		if char >= 'A' && char <= 'Z' {
			out[index] = char + caseOffset
		}
	}

	return string(out)
}

func FuzzIdentifierString36Equal(f *testing.F) {
	f.Add("", "")
	f.Add("RFID-ABC123", "rfid-abc123")
	f.Add("ABC", "ABD")
	f.Add("@", "`")
	f.Add("K", "K")

	f.Fuzz(func(t *testing.T, left, right string) {
		leftValue, errLeft := types.NewIdentifierString36(left)
		rightValue, errRight := types.NewIdentifierString36(right)

		if errLeft != nil || errRight != nil {
			return
		}

		same, err := types.NewIdentifierString36(left)
		if err != nil {
			t.Fatalf(unexpectedErrorFormat, err)
		}

		checkEqual(t, leftValue, rightValue, same)
	})
}

// checkEqual checks that Equal agrees with asciiLower in both directions,
// and that left equals same, a value built from the same text.
func checkEqual(t *testing.T, left, right, same types.IdentifierString36) {
	t.Helper()

	want := asciiLower(left.Value()) == asciiLower(right.Value())

	if got := left.Equal(right); got != want {
		t.Fatalf("Equal(%q, %q) = %t, want %t", left, right, got, want)
	}

	if got := right.Equal(left); got != want {
		t.Fatalf("Equal(%q, %q) = %t, want %t", right, left, got, want)
	}

	if !left.Equal(same) {
		t.Fatalf("Equal(%q, %q) = false, want true", left, left)
	}
}
