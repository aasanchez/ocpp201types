//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"reflect"
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

const (
	// maxFuzzStringLen is the longest input that a fuzz test checks.
	maxFuzzStringLen = 10000
	// skipLargeInput is the reason a fuzz test gives when it skips an
	// input longer than maxFuzzStringLen.
	skipLargeInput = "input too large"
	// unexpectedErrorFormat is the message for an error of the wrong kind.
	unexpectedErrorFormat = "unexpected error: %v"
	// zeroOnErrorMessage is the message for a constructor that returned an
	// error with a value that is not the zero value.
	zeroOnErrorMessage = "expected zero value on error"
	// seedZero is the integer seed 0.
	seedZero = 0
	// seedOne is the integer seed 1.
	seedOne = 1
	// seedMinusOne is the integer seed -1.
	seedMinusOne = -1
)

// isExpectedError reports whether err wraps ErrEmptyValue or
// ErrInvalidValue, the two sentinel errors of the package.
func isExpectedError(err error) bool {
	return errors.Is(err, types.ErrEmptyValue) ||
		errors.Is(err, types.ErrInvalidValue)
}

// isLengthOrCharsetError reports whether err is a valid failure of a string
// or identifierString constructor. Both types start their length at 0
// (Part 2, Generic, section 2.1.4), so an empty value is valid and the
// constructors never return ErrEmptyValue.
func isLengthOrCharsetError(err error) bool {
	return errors.Is(err, types.ErrInvalidValue) &&
		!errors.Is(err, types.ErrEmptyValue)
}

// checkRejected fails t unless isExpected reports true for err and value is
// the zero value of T: a constructor that returns an error returns the zero
// value with it. T can hold a slice, so the test compares with reflect.
func checkRejected[T any](
	t *testing.T,
	value T,
	err error,
	isExpected func(error) bool,
) {
	t.Helper()

	if !isExpected(err) {
		t.Fatalf(unexpectedErrorFormat, err)
	}

	if !reflect.ValueOf(&value).Elem().IsZero() {
		t.Fatal(zeroOnErrorMessage)
	}
}

// accepted reports whether a constructor accepted its input. When err is
// not nil, it checks the error with checkRejected and reports false.
func accepted[T any](t *testing.T, value T, err error) bool {
	t.Helper()

	if err != nil {
		checkRejected(t, value, err, isExpectedError)

		return false
	}

	return true
}

// skipLarge skips the fuzz input when it is longer than maxFuzzStringLen.
func skipLarge(t *testing.T, input string) {
	t.Helper()

	if len(input) > maxFuzzStringLen {
		t.Skip(skipLargeInput)
	}
}
