//go:build !functional && !integration

package ocpp201types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewChargingProfileType builds a default profile that limits
// charging to 16 A from the start of the schedule. The profile id, the
// schedule id, the stack level and the start period are all 0.
func ExampleNewChargingProfileType() {
	var zero types.Integer // the zero value of Integer is the number 0

	limit, err := types.NewDecimal("16")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriodType(
		types.ChargingSchedulePeriodTypeFields{
			StartPeriod:  zero,
			Limit:        limit,
			NumberPhases: nil,
			PhaseToUse:   nil,
			CustomData:   nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingScheduleType(
		types.ChargingScheduleTypeFields{
			Id:                     zero,
			StartSchedule:          nil,
			Duration:               nil,
			ChargingRateUnit:       types.ChargingRateUnitEnumTypeA,
			MinChargingRate:        nil,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{period},
			SalesTariff:            nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	purpose := types.ChargingProfilePurposeEnumTypeTxDefaultProfile

	profile, err := types.NewChargingProfileType(
		types.ChargingProfileTypeFields{
			Id:                     zero,
			StackLevel:             zero,
			ChargingProfilePurpose: purpose,
			ChargingProfileKind:    types.ChargingProfileKindEnumTypeAbsolute,
			RecurrencyKind:         nil,
			ValidFrom:              nil,
			ValidTo:                nil,
			TransactionId:          nil,
			ChargingSchedule:       []types.ChargingScheduleType{schedule},
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(profile)
	// Output:
	// ChargingProfileType{id: 0, stackLevel: 0, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Absolute, chargingSchedule: [1 item]}
}
