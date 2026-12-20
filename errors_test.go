//go:build !functional && !integration

package ocpp201types

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	// testFieldLimit and testFieldTimestamp are spec field names.
	testFieldLimit     = "limit"
	testFieldTimestamp = "timestamp"
	// testSectionPeriod is the section of ChargingSchedulePeriodType.
	testSectionPeriod = "Datatypes 2.11"
	// testIdType is the type of an idToken.
	testIdType = "identifierString[0..36]"
	// testRule is a Rule that the tests use.
	testRule = "rule"
	// testShortText is a one-letter field, value or rule.
	testShortText = "x"
	// testDigitOne is the text "1", a value and a leading digit.
	testDigitOne = "1"
	// testMebibyte is the length of a very long input.
	testMebibyte = 1 << 20
	// maxErrorTextLength is the longest error text that the tests allow
	// for a very long input.
	maxErrorTextLength = 200
)

// errOther is an error that is not a *ValidationError.
var errOther = errors.New("other")

// validationErrorCase is one ValidationError and the text that Error must
// return for it.
type validationErrorCase struct {
	name string
	err  ValidationError
	want string
}

func TestErrEmptyValue_NotNil(t *testing.T) {
	t.Parallel()

	if ErrEmptyValue == nil {
		t.Fatal("ErrEmptyValue should not be nil")
	}
}

func TestErrInvalidValue_NotNil(t *testing.T) {
	t.Parallel()

	if ErrInvalidValue == nil {
		t.Fatal("ErrInvalidValue should not be nil")
	}
}

func TestErrEmptyValue_Message(t *testing.T) {
	t.Parallel()

	expected := "value cannot be empty"
	if ErrEmptyValue.Error() != expected {
		t.Errorf("error message mismatch: want %q, got %q",
			expected, ErrEmptyValue.Error())
	}
}

func TestErrInvalidValue_Message(t *testing.T) {
	t.Parallel()

	expected := "invalid value"
	if ErrInvalidValue.Error() != expected {
		t.Errorf("error message mismatch: want %q, got %q",
			expected, ErrInvalidValue.Error())
	}
}

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	for _, test := range validationErrorCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.err.Error(); got != test.want {
				t.Errorf(ErrorMethodMismatch, "Error()", got, test.want)
			}
		})
	}
}

// validationErrorCases returns the cases of TestValidationError_Error.
//
//nolint:funlen // A table of test cases.
func validationErrorCases() []validationErrorCase {
	return []validationErrorCase{
		{
			name: "all parts",
			err: ValidationError{
				Field:   testFieldLimit,
				Type:    decimalType,
				Value:   "8.15",
				Rule:    fractionRule,
				Section: testSectionPeriod,
				Err:     ErrInvalidValue,
			},
			want: "limit: invalid value (4 bytes): the number of decimal " +
				"places SHALL NOT exceed the maximum of 3 (decimal, " +
				"OCPP 2.0.1 Part 2 Datatypes 2.11)",
		},
		{
			name: "empty value leaves out the value",
			err: ValidationError{
				Field:   testFieldTimestamp,
				Type:    dateTimeType,
				Value:   "",
				Rule:    "Required. The time of the event.",
				Section: dateTimeSection,
				Err:     ErrEmptyValue,
			},
			want: "timestamp: value cannot be empty: the time of the " +
				"event (dateTime, OCPP 2.0.1 Part 2 Generic 3.1)",
		},
		{
			name: "no field and no section",
			err: ValidationError{
				Field:   "",
				Type:    integerType,
				Value:   "2147483648",
				Rule:    integerRule,
				Section: "",
				Err:     ErrInvalidValue,
			},
			want: "invalid value (10 bytes): 32 bit (31 bit resolution, " +
				"1 sign bit) (integer)",
		},
		{
			name: "section without type",
			err: ValidationError{
				Field:   testShortText,
				Type:    "",
				Value:   "y",
				Rule:    "",
				Section: primitiveSection,
				Err:     ErrInvalidValue,
			},
			want: "x: invalid value (1 byte) (OCPP 2.0.1 Part 2 Generic 2.1.4)",
		},
		{
			name: "no parts",
			err: ValidationError{
				Field: "", Type: "", Value: "", Rule: "", Section: "", Err: nil,
			},
			want: ` (0 bytes)`,
		},
		{
			name: "idToken value is left out",
			err: ValidationError{
				Field:   "idToken",
				Type:    testIdType,
				Value:   "RFID-TAG-00000000000000000000000000001",
				Rule:    lengthRule(testIdType, identifierString36Max),
				Section: primitiveSection,
				Err:     ErrInvalidValue,
			},
			want: "idToken: invalid value (38 bytes): identifierString" +
				"[0..36] [at most 36 characters] (identifierString[0..36], " +
				"OCPP 2.0.1 Part 2 Generic 2.1.4)",
		},
	}
}

func TestValidationError_ErrorsIsAndAs(t *testing.T) {
	t.Parallel()

	_, err := NewIdentifierString20("RFID\tTAG")

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("errors.Is(%v, ErrInvalidValue) = false, want true", err)
	}

	if errors.Is(err, ErrEmptyValue) {
		t.Errorf("errors.Is(%v, ErrEmptyValue) = true, want false", err)
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
	}

	if validationErr.Section != primitiveSection {
		t.Errorf(
			ErrorMethodMismatch,
			"Section",
			validationErr.Section,
			primitiveSection,
		)
	}
}

func TestValidationErrors_Nil(t *testing.T) {
	t.Parallel()

	if got := ValidationErrors(nil); got != nil {
		t.Errorf(ErrorMethodMismatch, "ValidationErrors(nil)", got, nil)
	}
}

func TestValidationErrors_TypedNil(t *testing.T) {
	t.Parallel()

	var typedNil *ValidationError

	for name, err := range map[string]error{
		"typed nil":         typedNil,
		"joined typed nil":  errors.Join(typedNil, errOther),
		"wrapped typed nil": fmt.Errorf("wrapped: %w", typedNil),
	} {
		if got := ValidationErrors(err); got != nil {
			t.Errorf("%s: ValidationErrors() = %v, want nil", name, got)
		}
	}
}

func TestValidationErrors_NoValidationError(t *testing.T) {
	t.Parallel()

	if got := ValidationErrors(ErrInvalidValue); got != nil {
		t.Errorf(
			ErrorMethodMismatch,
			"ValidationErrors(ErrInvalidValue)",
			got,
			nil,
		)
	}
}

func TestValidationErrors_JoinedAndWrapped(t *testing.T) {
	t.Parallel()

	first := invalidValue(
		"a", integerType, testDigitOne, testRule, primitiveSection,
	)
	second := emptyValue("b", dateTimeType, testRule, dateTimeSection)
	err := fmt.Errorf(
		"context: %w",
		errors.Join(first, second, ErrInvalidValue),
	)

	got := ValidationErrors(err)
	if len(got) != twoItems || got[firstIndex] != first ||
		got[secondIndex] != second {
		t.Errorf(
			ErrorMethodMismatch,
			"ValidationErrors",
			got,
			[]*ValidationError{first, second},
		)
	}
}

func TestValidationError_ErrorTextHasNoLongValue(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("A", testMebibyte)

	_, err := NewString20(long)
	if err == nil {
		t.Fatalf(ErrorWantNonNil, "NewString20")
	}

	if len(err.Error()) > maxErrorTextLength {
		t.Errorf("len(Error()) = %d, want at most %d",
			len(err.Error()), maxErrorTextLength)
	}

	if !strings.Contains(err.Error(), "(1048576 bytes)") {
		t.Errorf("Error() = %q, want the byte count", err.Error())
	}

	if got := ValidationErrors(err)[firstIndex].Value; got != long {
		t.Errorf("Value has %d bytes, want %d", len(got), len(long))
	}
}

func TestErrorRule(t *testing.T) {
	t.Parallel()

	cases := []struct {
		rule string
		want string
	}{
		{"", ""},
		{
			"Required. The unit of measure Limit is expressed in.",
			"the unit of measure Limit is expressed in",
		},
		{"Optional. Raw or signed data.", "raw or signed data"},
		{"Only printable ASCII allowed", "only printable ASCII allowed"},
		{"A value", "a value"},
		{"RFC 3339 date-time", "RFC 3339 date-time"},
		{"SHALL be 0.", "SHALL be 0"},
		{testShortText, testShortText},
		{"already lower case", "already lower case"},
	}

	for _, test := range cases {
		if got := errorRule(test.rule); got != test.want {
			t.Errorf("errorRule(%q) = %q, want %q", test.rule, got, test.want)
		}
	}
}

// checkPackageLimit fails the test unless err holds one [*ValidationError]
// that wraps ErrInvalidValue, has no Section and has a Rule that starts
// with "package limit: ", the form that the ErrInvalidValue godoc states.
func checkPackageLimit(t *testing.T, name string, err error) {
	t.Helper()

	errs := ValidationErrors(err)
	if len(errs) != oneItem {
		t.Fatalf(
			"%s: got %d validation errors, want 1: %v",
			name,
			len(errs),
			err,
		)
	}

	if !errors.Is(errs[firstIndex], ErrInvalidValue) {
		t.Errorf(
			"%s: error = %v, want %v",
			name,
			errs[firstIndex],
			ErrInvalidValue,
		)
	}

	if errs[firstIndex].Section != "" {
		t.Errorf("%s: Section = %q, want empty", name, errs[firstIndex].Section)
	}

	if !strings.HasPrefix(errs[firstIndex].Rule, "package limit: ") {
		t.Errorf(
			"%s: Rule = %q, want the prefix %q",
			name,
			errs[firstIndex].Rule,
			"package limit: ",
		)
	}
}

func TestValidationError_PackageLimits(t *testing.T) {
	t.Parallel()

	_, err := NewDateTime("2016-12-31T23:59:60Z")
	checkPackageLimit(t, "leap second", err)

	_, err = NewDateTime("9999-12-31T23:59:59-01:00")
	checkPackageLimit(t, "year after 9999 in UTC", err)

	huge, err := NewDecimal(
		testDigitOne + strings.Repeat(testZeroText, testDecimalHugeZeros),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = huge.Float64()
	checkPackageLimit(t, "Decimal.Float64 out of range", err)
}

// testOuterField is the field that TestInField adds to the path.
const testOuterField = "additionalInfo"

func TestInField(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"":       testOuterField,
		"type":   "additionalInfo.type",
		"[0].id": "additionalInfo[0].id",
	}

	for inner, want := range tests {
		validationErr := invalidValue(
			inner, integerType, testDigitOne, testRule, primitiveSection,
		)

		err := inField(testOuterField, validationErr)
		if !errors.Is(err, validationErr) || validationErr.Field != want {
			t.Errorf("inField(%q) Field = %q, want %q",
				inner, validationErr.Field, want)
		}
	}

	err := inField(testOuterField, nil)
	if err != nil {
		t.Errorf(ErrorMethodMismatch, "inField(nil)", err, nil)
	}
}
