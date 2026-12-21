//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewString50 builds a string[0..50], the type of fields such as
// VendorId. The length counts characters, not bytes.
func ExampleNewString50() {
	vendor, err := types.NewString50("Énergie Électrique")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(vendor)
	// Output:
	// Énergie Électrique
}

// ExampleNewString20_tooLong shows the error for a value longer than the
// maximum length.
func ExampleNewString20_tooLong() {
	_, err := types.NewString20("a value of 21 letters")

	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true
	// invalid value (21 bytes): string[0..20] [at most 20 characters] (string[0..20], OCPP 2.0.1 Part 2 Generic 2.1.4)
}

// ExampleNewIdentifierString36 builds an identifierString[0..36], the type
// of fields such as idToken. Only a-z, A-Z, 0-9 and the characters
// *-_=:+|@. are allowed.
func ExampleNewIdentifierString36() {
	idToken, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(idToken)

	_, err = types.NewIdentifierString36("04 A1")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// 04A1B2C3
	// true
}

// ExampleIdentifierString36_Equal shows that an identifierString is
// case-insensitive (section 2.1.4). Use Equal, not ==, to compare two
// values as the spec does.
func ExampleIdentifierString36_Equal() {
	upper, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	lower, err := types.NewIdentifierString36("04a1b2c3")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(upper.Equal(lower))
	fmt.Println(upper == lower)
	// Output:
	// true
	// false
}
