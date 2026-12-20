//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewNetworkConnectionProfileType shows the rule of section 3.61:
// "SOAP is currently not a valid value for OCPP 2.0."
func ExampleNewNetworkConnectionProfileType() {
	const seconds, securityProfile = 30, 2

	url, err := types.NewString512("wss://csms.example/ocpp")
	if err != nil {
		fmt.Println(err)

		return
	}

	timeout, err := types.NewInteger(seconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	profile, err := types.NewInteger(securityProfile)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, transport := range []types.OCPPTransportEnumType{
		types.OCPPTransportEnumTypeJSON,
		types.OCPPTransportEnumTypeSOAP,
	} {
		_, err = types.NewNetworkConnectionProfileType(
			types.NetworkConnectionProfileTypeFields{
				OcppVersion:     types.OCPPVersionEnumTypeOCPP20,
				OcppTransport:   transport,
				OcppCsmsUrl:     url,
				MessageTimeout:  timeout,
				SecurityProfile: profile,
				OcppInterface:   types.OCPPInterfaceEnumTypeWired0,
				Vpn:             nil,
				Apn:             nil,
				CustomData:      nil,
			},
		)
		fmt.Println(transport, errors.Is(err, types.ErrInvalidValue))
	}
	// Output:
	// JSON false
	// SOAP true
}
