//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewDCChargingParametersType shows the range rule of stateOfCharge:
// section 2.21 gives it the type "integer, 0 <= val <= 100", so 101 fails.
func ExampleNewDCChargingParametersType() {
	const amps, volts = 200, 800

	const valid, tooHigh = 40, 101 // stateOfCharge in percent

	maxCurrent, err := types.NewInteger(amps)
	if err != nil {
		fmt.Println(err)

		return
	}

	maxVoltage, err := types.NewInteger(volts)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, percent := range []int{valid, tooHigh} {
		stateOfCharge, err := types.NewInteger(percent)
		if err != nil {
			fmt.Println(err)

			return
		}

		params, err := types.NewDCChargingParametersType(
			types.DCChargingParametersTypeFields{
				EvMaxCurrent:     maxCurrent,
				EvMaxVoltage:     maxVoltage,
				EnergyAmount:     nil,
				EvMaxPower:       nil,
				StateOfCharge:    &stateOfCharge,
				EvEnergyCapacity: nil,
				FullSoC:          nil,
				BulkSoC:          nil,
				CustomData:       nil,
			},
		)
		if err != nil {
			fmt.Println(percent, errors.Is(err, types.ErrInvalidValue))

			continue
		}

		fmt.Println(params)
	}
	// Output:
	// DCChargingParametersType{evMaxCurrent: 200, evMaxVoltage: 800, stateOfCharge: 40}
	// 101 true
}
