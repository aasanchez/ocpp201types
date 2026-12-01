package ocpp201types

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// primitiveSection is the section of Part 2 that defines the primitive
	// datatypes: Generic, 2.1.4 Primitive Datatypes (Table 1).
	primitiveSection = "Generic 2.1.4"
	// stringRule is the rule of Table 1 for the datatype string.
	stringRule = "The characters defined in the UTF-8 character set are " +
		"allowed to be used."
	// identifierStringRule is the rule of Table 1 for the datatype
	// identifierString.
	identifierStringRule = "This is a case-insensitive dataType and can " +
		"only contain characters from the following character set: a-z, " +
		"A-Z, 0-9, '*', '-', '_', '=', ':', '+', '|', '@', '.'"
	// identifierStringSymbols are the characters of the identifierString
	// character set that are not letters or digits.
	identifierStringSymbols = "*-_=:+|@."
)

// lengthRule returns the Rule for a value longer than the maximum length
// of ocppType, for example "string[0..20] [at most 20 characters]". The
// spec writes the length in the field tables, as the type of the field.
func lengthRule(ocppType string, maxLen int) string {
	return ocppType + " [at most " + strconv.Itoa(maxLen) + " characters]"
}

// lengthError returns the [*ValidationError] for input when it is longer
// than maxLen characters, and nil otherwise. The spec counts the length in
// characters, as the JSON schemas do (maxLength), not in bytes.
func lengthError(input string, maxLen int, ocppType string) error {
	if utf8.RuneCountInString(input) <= maxLen {
		return nil
	}

	return invalidValue(
		"",
		ocppType,
		input,
		lengthRule(ocppType, maxLen),
		primitiveSection,
	)
}

// newString checks input against the rules of a string[0..maxLen]: valid
// UTF-8 and at most maxLen characters. ocppType is the type as the spec
// writes it, for example "string[0..20]". It returns an error that joins
// one [*ValidationError] for each rule that fails. An empty input is
// valid: the length starts at 0.
func newString(input string, maxLen int, ocppType string) (string, error) {
	errs := []error{lengthError(input, maxLen, ocppType)}

	if !utf8.ValidString(input) {
		errs = append(errs, invalidValue(
			"",
			ocppType,
			input,
			stringRule,
			primitiveSection,
		))
	}

	err := errors.Join(errs...)
	if err != nil {
		return "", err
	}

	return input, nil
}

// newIdentifierString checks input against the rules of an
// identifierString[0..maxLen]: only characters of the identifierString
// character set and at most maxLen characters. ocppType is the type as the
// spec writes it, for example "identifierString[0..36]". It returns an
// error that joins one [*ValidationError] for each rule that fails. An
// empty input is valid: the length starts at 0.
func newIdentifierString(
	input string,
	maxLen int,
	ocppType string,
) (string, error) {
	errs := []error{lengthError(input, maxLen, ocppType)}

	if !isIdentifierString(input) {
		errs = append(errs, invalidValue(
			"",
			ocppType,
			input,
			identifierStringRule,
			primitiveSection,
		))
	}

	err := errors.Join(errs...)
	if err != nil {
		return "", err
	}

	return input, nil
}

// isIdentifierString reports whether every byte of value is in the
// identifierString character set. Every character of the set is ASCII, so
// a byte of a multi-byte UTF-8 character is never in the set.
func isIdentifierString(value string) bool {
	for index := range len(value) {
		if !isIdentifierChar(value[index]) {
			return false
		}
	}

	return true
}

// isIdentifierChar reports whether char is in the identifierString
// character set: a-z, A-Z, 0-9 and the symbols identifierStringSymbols.
func isIdentifierChar(char byte) bool {
	return char >= 'a' && char <= 'z' ||
		char >= 'A' && char <= 'Z' ||
		char >= '0' && char <= '9' ||
		strings.ContainsRune(identifierStringSymbols, rune(char))
}
