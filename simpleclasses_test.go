//go:build !functional && !integration

package ocpp201types

import "testing"

func TestNewAdditionalInfoType(t *testing.T) {
	t.Parallel()

	custom := testCustomData(t)
	info := NewAdditionalInfoType(AdditionalInfoTypeFields{
		AdditionalIdToken: must[IdentifierString36](t)(
			NewIdentifierString36("1234"),
		),
		Type:       must[String50](t)(NewString50("DriverCard")),
		CustomData: &custom,
	})

	if info.AdditionalIdToken().Value() != "1234" ||
		info.Type().Value() != "DriverCard" ||
		info.CustomData().VendorId().Value() != testVendorId {
		t.Errorf(errAccessorsFmt, info)
	}

	want := "AdditionalInfoType{additionalIdToken: 1234, type: DriverCard, " +
		"customData: CustomDataType{vendorId: com.example, " +
		"properties: [1 item]}}"
	wantString(t, info.String(), want)
}

func TestNewStatusInfoType(t *testing.T) {
	t.Parallel()

	reason := must[String20](t)(NewString20("InvalidValue"))
	detail := must[String512](t)(NewString512("Unknown EVSE"))

	status := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     reason,
		AdditionalInfo: &detail,
		CustomData:     nil,
	})

	if status.ReasonCode() != reason || *status.AdditionalInfo() != detail ||
		status.CustomData() != nil {
		t.Errorf(errAccessorsFmt, status)
	}

	wantString(t, status.String(),
		"StatusInfoType{reasonCode: InvalidValue, additionalInfo: "+
			"Unknown EVSE}")

	empty := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     reason,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if empty.AdditionalInfo() != nil {
		t.Errorf(ErrorMethodMismatch, "AdditionalInfo()", "set", nil)
	}
}

func TestNewVariableType(t *testing.T) {
	t.Parallel()

	name := must[IdentifierString50](t)(NewIdentifierString50("Available"))
	instance := must[IdentifierString50](t)(NewIdentifierString50("Main"))

	variable := NewVariableType(VariableTypeFields{
		Name:       name,
		Instance:   &instance,
		CustomData: nil,
	})

	if variable.Name() != name || *variable.Instance() != instance ||
		variable.CustomData() != nil {
		t.Errorf(errAccessorsFmt, variable)
	}

	wantString(t, variable.String(),
		"VariableType{name: Available, instance: Main}")
}
