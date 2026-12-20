//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleParseConnectorStatusEnumType shows that Parse<Type> accepts only
// the exact spelling of section 3.23.
func ExampleParseConnectorStatusEnumType() {
	for _, input := range []string{"Occupied", "occupied", ""} {
		status, err := types.ParseConnectorStatusEnumType(input)
		fmt.Printf("%q %q invalid=%t empty=%t\n", input, status,
			errors.Is(err, types.ErrInvalidValue),
			errors.Is(err, types.ErrEmptyValue))
	}
	// Output:
	// "Occupied" "Occupied" invalid=false empty=false
	// "occupied" "" invalid=true empty=false
	// "" "" invalid=false empty=true
}

// ExampleConnectorStatusEnumType_IsValid shows that a conversion from text
// does not check the value: IsValid does.
func ExampleConnectorStatusEnumType_IsValid() {
	fmt.Println(types.ConnectorStatusEnumTypeFaulted.IsValid())
	fmt.Println(types.ConnectorStatusEnumType("Charging").IsValid())
	// Output:
	// true
	// false
}
