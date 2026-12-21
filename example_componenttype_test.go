//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewComponentType names the connector component of EVSE 1.
func ExampleNewComponentType() {
	const evseNumber, connectorNumber = 1, 2

	evseId, err := types.NewInteger(evseNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(connectorNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	evse, err := types.NewEVSEType(types.EVSETypeFields{
		Id:          evseId,
		ConnectorId: &connectorId,
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	name, err := types.NewIdentifierString50("Connector")
	if err != nil {
		fmt.Println(err)

		return
	}

	component, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       name,
		Instance:   nil,
		Evse:       &evse,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(component)
	// Output:
	// ComponentType{name: Connector, evse: EVSEType{id: 1, connectorId: 2}}
}

// ExampleNewEVSEType_zeroId shows that an EVSE id is greater than 0
// (section 2.23).
func ExampleNewEVSEType_zeroId() {
	_, err := types.NewEVSEType(types.EVSETypeFields{
		Id:          types.Integer{},
		ConnectorId: nil,
		CustomData:  nil,
	})

	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true
	// id: invalid value (1 byte): EVSE Identifier. This contains a number (> 0) designating an EVSE of the Charging Station (integer, OCPP 2.0.1 Part 2 Datatypes 2.23)
}
