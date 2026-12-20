//go:build !functional && !integration

package ocpp201types

import (
	"strings"
	"testing"
	"unicode"
)

// testUnknownValue is not a value of any enumeration.
const testUnknownValue = "Bogus"

// enumCase is one enumeration: its spec name, its section, its values as
// text, and functions that call IsValid, String and Parse<Type>.
type enumCase struct {
	ocppType string
	section  string
	values   []string
	isValid  func(input string) bool
	text     func(input string) string
	parse    func(input string) (string, error)
}

// enumCaseOf returns the enumCase of the enumeration T.
func enumCaseOf[T interface {
	enumeration
	String() string
}](
	ocppType, section string,
	values []T,
	parse func(string) (T, error),
) enumCase {
	texts := make([]string, len(values))
	for index, value := range values {
		texts[index] = string(value)
	}

	return enumCase{
		ocppType: ocppType,
		section:  section,
		values:   texts,
		isValid:  func(input string) bool { return T(input).IsValid() },
		text:     func(input string) string { return T(input).String() },
		parse: func(input string) (string, error) {
			value, err := parse(input)

			return string(value), err
		},
	}
}

// enumCases returns one case for each enumeration of the package.
func enumCases() []enumCase {
	return append([]enumCase{
		enumCaseOf(
			authorizationStatusType,
			authorizationStatusSection,
			[]AuthorizationStatusEnumType{
				AuthorizationStatusEnumTypeAccepted,
				AuthorizationStatusEnumTypeBlocked,
				AuthorizationStatusEnumTypeConcurrentTx,
				AuthorizationStatusEnumTypeExpired,
				AuthorizationStatusEnumTypeInvalid,
				AuthorizationStatusEnumTypeNoCredit,
				AuthorizationStatusEnumTypeNotAllowedTypeEVSE,
				AuthorizationStatusEnumTypeNotAtThisLocation,
				AuthorizationStatusEnumTypeNotAtThisTime,
				AuthorizationStatusEnumTypeUnknown,
			},
			ParseAuthorizationStatusEnumType,
		),
		enumCaseOf(
			idTokenEnumType,
			idTokenEnumSection,
			[]IdTokenEnumType{
				IdTokenEnumTypeCentral,
				IdTokenEnumTypeEMAID,
				IdTokenEnumTypeISO14443,
				IdTokenEnumTypeISO15693,
				IdTokenEnumTypeKeyCode,
				IdTokenEnumTypeLocal,
				IdTokenEnumTypeMacAddress,
				IdTokenEnumTypeNoAuthorization,
			},
			ParseIdTokenEnumType,
		),
		enumCaseOf(
			messageFormatType,
			messageFormatSection,
			[]MessageFormatEnumType{
				MessageFormatEnumTypeASCII,
				MessageFormatEnumTypeHTML,
				MessageFormatEnumTypeURI,
				MessageFormatEnumTypeUTF8,
			},
			ParseMessageFormatEnumType,
		),
	}, generatedEnumCases()...)
}

func TestEnumerations_Valid(t *testing.T) {
	t.Parallel()

	for _, test := range enumCases() {
		for _, value := range test.values {
			checkEnumValue(t, test, value)
		}
	}
}

// checkEnumValue fails the test unless value is a valid value of test, and
// String and Parse<Type> return it unchanged.
func checkEnumValue(t *testing.T, test enumCase, value string) {
	t.Helper()

	if !test.isValid(value) {
		t.Errorf(ErrorIsValidFalse, test.ocppType+"("+value+")")
	}

	if got := test.text(value); got != value {
		t.Errorf(ErrorMethodMismatch, methodString, got, value)
	}

	got, err := test.parse(value)
	if err != nil || got != value {
		t.Errorf("Parse%s(%q) = %q, %v, want %q, nil",
			test.ocppType, value, got, err, value)
	}
}

func TestEnumerations_Invalid(t *testing.T) {
	t.Parallel()

	for _, test := range enumCases() {
		inputs := []string{
			testUnknownValue,
			swapCase(test.values[firstIndex]),
			" " + test.values[firstIndex],
		}

		for _, input := range inputs {
			if test.isValid(input) {
				t.Errorf(ErrorIsValidTrue, test.ocppType+"("+input+")")
			}

			_, err := test.parse(input)
			requireValidationError(t, err, ValidationError{
				Field:   "",
				Type:    test.ocppType,
				Value:   input,
				Rule:    enumRule(test.ocppType),
				Section: test.section,
				Err:     ErrInvalidValue,
			})
		}
	}
}

func TestEnumerations_Empty(t *testing.T) {
	t.Parallel()

	for _, test := range enumCases() {
		if test.isValid("") {
			t.Errorf(ErrorIsValidTrue, test.ocppType+"(\"\")")
		}

		got, err := test.parse("")
		if got != "" {
			t.Errorf("Parse%s(\"\") = %q, want \"\"", test.ocppType, got)
		}

		requireValidationError(t, err, ValidationError{
			Field: "",
			Type:  test.ocppType,
			Value: "",
			Rule: "the empty string is not a value of the " +
				test.ocppType + " enumeration",
			Section: test.section,
			Err:     ErrEmptyValue,
		})
	}
}

// swapCase returns value with the case of each letter swapped, so that the
// result differs from value only by case.
func swapCase(value string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsUpper(char) {
			return unicode.ToLower(char)
		}

		return unicode.ToUpper(char)
	}, value)
}
