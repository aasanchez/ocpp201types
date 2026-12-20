//go:build !functional && !integration

package ocpp201types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewVariableAttributeType shows the rule of section 2.50: value
// "May only be omitted when mutability is set to 'WriteOnly'."
func ExampleNewVariableAttributeType() {
	for _, mutability := range []types.MutabilityEnumType{
		types.MutabilityEnumTypeWriteOnly,
		types.MutabilityEnumTypeReadWrite,
	} {
		_, err := types.NewVariableAttributeType(
			types.VariableAttributeTypeFields{
				Type:       nil,
				Value:      nil,
				Mutability: &mutability,
				Persistent: nil,
				Constant:   nil,
				CustomData: nil,
			},
		)
		fmt.Println(mutability, err)
	}
	// Output:
	// WriteOnly <nil>
	// ReadWrite value: value cannot be empty: value of the attribute. May only be omitted when mutability is set to 'WriteOnly' (string[0..2500], OCPP 2.0.1 Part 2 Datatypes 2.50)
}
