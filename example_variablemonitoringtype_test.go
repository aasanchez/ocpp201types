//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewVariableMonitoringType shows the severity rule of section 2.52:
// "The severity range is 0-9", so 5 (Alert) passes and 10 fails.
func ExampleNewVariableMonitoringType() {
	const alert, outOfRange = 5, 10

	threshold, err := types.NewDecimal("230")
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, level := range []int{alert, outOfRange} {
		severity, err := types.NewInteger(level)
		if err != nil {
			fmt.Println(err)

			return
		}

		monitor, err := types.NewVariableMonitoringType(
			types.VariableMonitoringTypeFields{
				Id:          types.Integer{},
				Transaction: false,
				Value:       threshold,
				Type:        types.MonitorEnumTypeUpperThreshold,
				Severity:    severity,
				CustomData:  nil,
			},
		)
		if err != nil {
			fmt.Println(level, errors.Is(err, types.ErrInvalidValue))

			continue
		}

		fmt.Println(monitor)
	}
	// Output:
	// VariableMonitoringType{id: 0, transaction: false, value: 230, type: UpperThreshold, severity: 5}
	// 10 true
}
