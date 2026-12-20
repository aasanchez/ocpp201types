//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"
	"strings"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleValidationError shows how to use errors.AsType to read the OCPP
// type, the rejected value, the rule and the spec section of a validation
// error. Section 3.1 allows at most 3 decimal places in a dateTime.
func ExampleValidationError() {
	_, err := types.NewDateTime("2024-01-15T10:30:00.1234Z")

	if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
		fmt.Println("Type:   ", validationErr.Type)
		fmt.Println("Value:  ", validationErr.Value)
		fmt.Println("Rule:   ", validationErr.Rule)
		fmt.Println("Section:", validationErr.Section)
	}

	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// Type:    dateTime
	// Value:   2024-01-15T10:30:00.1234Z
	// Rule:    The number of decimal places SHALL NOT exceed the maximum of 3.
	// Section: Generic 3.1
	// true
}

// ExampleValidationError_Error shows the error text. It gives the length of
// the rejected value in bytes, never the value itself, so that an idToken
// does not reach the logs.
func ExampleValidationError_Error() {
	const tooLong = "RFID-TAG-00000000000000000000000000001" // 38 characters

	_, err := types.NewIdentifierString36(tooLong)

	fmt.Println(err)
	// Output:
	// invalid value (38 bytes): identifierString[0..36] [at most 36 characters] (identifierString[0..36], OCPP 2.0.1 Part 2 Generic 2.1.4)
}

// ExampleValidationErrors shows how to list every rule that a value breaks.
// NewString20 checks the length and the UTF-8 encoding, and joins the
// errors.
func ExampleValidationErrors() {
	const maxLength = 20

	tooLongAndNotUTF8 := strings.Repeat("a", maxLength) + "\xff"

	_, err := types.NewString20(tooLongAndNotUTF8)

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Rule)
	}
	// Output:
	// string[0..20] [at most 20 characters]
	// The characters defined in the UTF-8 character set are allowed to be used.
}
