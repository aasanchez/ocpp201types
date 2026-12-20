//go:build !functional && !integration

package ocpp201types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewInteger builds an interval of one hour, in seconds.
func ExampleNewInteger() {
	const interval = 3600 // seconds

	num, err := types.NewInteger(interval)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.String())
	// Output:
	// 3600
}

// ExampleNewInteger_negative shows that Integer accepts negative values.
// Table 1 (section 2.1.4) defines integer with a sign bit. A field with a
// stricter rule in the spec checks it where the field is built.
func ExampleNewInteger_negative() {
	const negative = -42

	num, err := types.NewInteger(negative)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.Value())
	// Output:
	// -42
}
