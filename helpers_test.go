//go:build !functional && !integration

package ocpp201types

import (
	"errors"
	"testing"
)

// Format strings for test failure messages. They are defined in a _test.go
// file so that they are not part of the public API.
const (
	// ErrorWantContains is used in tests to verify error messages contain
	// expected substrings. The first parameter is the actual error, and the
	// second parameter is the expected substring.
	ErrorWantContains = "error = %v, want error containing '%s'"

	// ErrorWantNil is used in tests when an error was expected but nil was
	// returned. Parameter: description of the condition that should have
	// caused an error.
	ErrorWantNil = "error = nil, want error for %s"

	// ErrorWantNonNil is used in tests when a value was expected but nil was
	// returned. Parameter: field name that should have been non-nil.
	ErrorWantNonNil = "%s = nil, want non-nil"

	// ErrorMethodMismatch is used in tests to format method return value
	// comparison failures. The first parameter is the type/method name,
	// the second parameter is the actual value, and the third parameter
	// is the expected value.
	ErrorMethodMismatch = "%s = %v, want %v"

	// ErrorIsValidTrue is used in tests when IsValid() returned true but
	// false was expected. Parameter: the type name and value tested.
	ErrorIsValidTrue = "%s.IsValid() = true, want false"

	// ErrorIsValidFalse is used in tests when IsValid() returned false but
	// true was expected. Parameter: the type name and value tested.
	ErrorIsValidFalse = "%s.IsValid() = false, want true"
)

// requireValidationError checks that err holds exactly one
// *ValidationError and that it equals want.
func requireValidationError(t *testing.T, err error, want ValidationError) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != oneItem {
		t.Fatalf("ValidationErrors(%v) has %d errors, want 1", err, len(found))
	}

	if *found[firstIndex] != want {
		t.Errorf("ValidationError = %#v, want %#v", *found[firstIndex], want)
	}
}

// float64Of returns decimal.Float64() and fails the test if Float64
// reports an error.
func float64Of(t *testing.T, decimal Decimal) float64 {
	t.Helper()

	value, err := decimal.Float64()
	if err != nil {
		t.Fatalf("Decimal.Float64() error = %v, want nil", err)
	}

	return value
}

const (
	// errAccessorsFmt formats a value whose accessors return the wrong
	// values.
	errAccessorsFmt = "accessors = %v"
	// methodString names the String method in a test failure.
	methodString = "String()"
	// errUnexpectedFmt formats an unexpected error in a test failure.
	errUnexpectedFmt = "unexpected error: %v"
	// testNotADate is text that is not a dateTime.
	testNotADate = "not-a-date"
	// firstIndex and secondIndex are the indexes of the first two elements
	// of a list.
	firstIndex  = 0
	secondIndex = 1
	// noItems, oneItem and twoItems are lengths of a list.
	noItems  = 0
	oneItem  = 1
	twoItems = 2
)

// mustInteger returns NewInteger(value) and fails the test on an error.
func mustInteger(t *testing.T, value int) Integer {
	t.Helper()

	integer, err := NewInteger(value)
	if err != nil {
		t.Fatalf("NewInteger(%d) error = %v", value, err)
	}

	return integer
}

// must returns value and fails the test if err is not nil. Use it with a
// constructor call: must(t)(NewString20("x")).
func must[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatalf(errUnexpectedFmt, err)
		}

		return value
	}
}

// requireFieldErrors fails the test unless err holds one
// *ValidationError for each field of fields, in order, and each wraps
// sentinel.
func requireFieldErrors(
	t *testing.T,
	err error,
	sentinel error,
	fields ...string,
) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != len(fields) {
		t.Fatalf("%d errors, want %d: %v", len(found), len(fields), err)
	}

	for index, field := range fields {
		if found[index].Field != field {
			t.Errorf("error %d: Field = %q, want %q",
				index, found[index].Field, field)
		}

		if !errors.Is(found[index], sentinel) {
			t.Errorf("error %d: %v does not wrap %v",
				index, found[index], sentinel)
		}
	}
}

// wantString fails the test if got, the result of String, is not want.
func wantString(t *testing.T, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf(ErrorMethodMismatch, methodString, got, want)
	}
}
