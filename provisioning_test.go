//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testSecret is a password and a key of the tests.
	testSecret = "secret"
	// testSimPin is a SIM card pin code.
	testSimPin = 1234
	// testMessageTimeout is a messageTimeout in seconds.
	testMessageTimeout = 30
	// testSecurityProfile is a securityProfile.
	testSecurityProfile = 2
)

func TestNewModemType(t *testing.T) {
	t.Parallel()

	iccid := must[IdentifierString20](t)(
		NewIdentifierString20("8931440400012345678"),
	)
	imsi := must[IdentifierString20](t)(
		NewIdentifierString20("204043000000001"),
	)
	custom := testCustomData(t)

	modem := NewModemType(ModemTypeFields{
		Iccid:      &iccid,
		Imsi:       &imsi,
		CustomData: &custom,
	})
	if *modem.Iccid() != iccid || *modem.Imsi() != imsi ||
		modem.CustomData() == nil {
		t.Errorf(errAccessorsFmt, modem)
	}

	wantString(t, ModemType{}.String(), "ModemType{}")
	wantString(t, NewModemType(ModemTypeFields{
		Iccid: &iccid, Imsi: &imsi, CustomData: nil,
	}).String(),
		"ModemType{iccid: 8931440400012345678, imsi: 204043000000001}")
}

func TestNewChargingStationType(t *testing.T) {
	t.Parallel()

	serial := must[String25](t)(NewString25("SN-0001"))
	firmware := must[String50](t)(NewString50("1.2.3"))
	modem := NewModemType(ModemTypeFields{
		Iccid: nil, Imsi: nil, CustomData: nil,
	})
	station := NewChargingStationType(ChargingStationTypeFields{
		SerialNumber:    &serial,
		Model:           must[String20](t)(NewString20("AC-22")),
		VendorName:      must[String50](t)(NewString50("Example")),
		FirmwareVersion: &firmware,
		Modem:           &modem,
		CustomData:      nil,
	})

	if *station.SerialNumber() != serial ||
		station.Model().Value() != "AC-22" ||
		station.VendorName().Value() != "Example" ||
		*station.FirmwareVersion() != firmware ||
		station.Modem() == nil || station.CustomData() != nil {
		t.Errorf(errAccessorsFmt, station)
	}

	wantString(t, station.String(),
		"ChargingStationType{serialNumber: SN-0001, model: AC-22, "+
			"vendorName: Example, firmwareVersion: 1.2.3, modem: ModemType{}}")
}

// apnFields returns the fields of an APNType with only the required
// fields set.
func apnFields(t *testing.T) APNTypeFields {
	t.Helper()

	return APNTypeFields{
		Apn: must[String512](t)(
			NewString512("internet.example"),
		),
		ApnUserName:             nil,
		ApnPassword:             nil,
		SimPin:                  nil,
		PreferredNetwork:        nil,
		UseOnlyPreferredNetwork: nil,
		ApnAuthentication:       APNAuthenticationEnumTypeAUTO,
		CustomData:              nil,
	}
}

func TestNewAPNType(t *testing.T) {
	t.Parallel()

	user := must[String20](t)(NewString20("user"))
	password := must[String20](t)(NewString20(testSecret))
	pin := mustInteger(t, testSimPin)
	network := must[IdentifierString6](t)(NewIdentifierString6("20404"))
	only := true

	fields := apnFields(t)
	fields.ApnUserName = &user
	fields.ApnPassword = &password
	fields.SimPin = &pin
	fields.PreferredNetwork = &network
	fields.UseOnlyPreferredNetwork = &only

	apn := must[APNType](t)(NewAPNType(fields))
	if apn.Apn().Value() != "internet.example" ||
		*apn.ApnUserName() != user || *apn.ApnPassword() != password ||
		*apn.SimPin() != pin || *apn.PreferredNetwork() != network ||
		!*apn.UseOnlyPreferredNetwork() ||
		apn.ApnAuthentication() != APNAuthenticationEnumTypeAUTO ||
		apn.CustomData() != nil {
		t.Errorf(errAccessorsFmt, apn)
	}

	wantString(t, apn.String(),
		"APNType{apn: internet.example, apnUserName: user, "+
			"apnPassword: [hidden], simPin: [hidden], "+
			"preferredNetwork: 20404, useOnlyPreferredNetwork: true, "+
			"apnAuthentication: AUTO}")
}

func TestNewAPNType_ApnAuthentication(t *testing.T) {
	t.Parallel()

	fields := apnFields(t)
	fields.ApnAuthentication = ""
	_, err := NewAPNType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, "apnAuthentication")

	fields.ApnAuthentication = testUnknownValue
	_, err = NewAPNType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "apnAuthentication")
}

// vpnFields returns the fields of a VPNType with only the required fields
// set.
func vpnFields(t *testing.T) VPNTypeFields {
	t.Helper()

	return VPNTypeFields{
		Server:     must[String512](t)(NewString512("vpn.example")),
		User:       must[String20](t)(NewString20("cs01")),
		Group:      nil,
		Password:   must[String20](t)(NewString20(testSecret)),
		Key:        must[String255](t)(NewString255("shared")),
		Type:       VPNEnumTypeIPSec,
		CustomData: nil,
	}
}

func TestNewVPNType(t *testing.T) {
	t.Parallel()

	group := must[String20](t)(NewString20("chargers"))
	fields := vpnFields(t)
	fields.Group = &group

	vpn := must[VPNType](t)(NewVPNType(fields))
	if vpn.Server().Value() != "vpn.example" ||
		vpn.User().Value() != "cs01" || *vpn.Group() != group ||
		vpn.Password().Value() != testSecret ||
		vpn.Key().Value() != "shared" || vpn.Type() != VPNEnumTypeIPSec ||
		vpn.CustomData() != nil {
		t.Errorf(errAccessorsFmt, vpn)
	}

	wantString(t, vpn.String(),
		"VPNType{server: vpn.example, user: cs01, group: chargers, "+
			"password: [hidden], key: [hidden], type: IPSec}")
}

func TestNewVPNType_Type(t *testing.T) {
	t.Parallel()

	fields := vpnFields(t)
	fields.Type = ""
	_, err := NewVPNType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, "type")

	fields.Type = testUnknownValue
	_, err = NewVPNType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "type")
}

// networkProfileFields returns the fields of a NetworkConnectionProfileType
// with only the required fields set.
func networkProfileFields(t *testing.T) NetworkConnectionProfileTypeFields {
	t.Helper()

	return NetworkConnectionProfileTypeFields{
		OcppVersion:   OCPPVersionEnumTypeOCPP20,
		OcppTransport: OCPPTransportEnumTypeJSON,
		OcppCsmsUrl: must[String512](t)(
			NewString512("wss://csms.example/ocpp"),
		),
		MessageTimeout:  mustInteger(t, testMessageTimeout),
		SecurityProfile: mustInteger(t, testSecurityProfile),
		OcppInterface:   OCPPInterfaceEnumTypeWired0,
		Vpn:             nil,
		Apn:             nil,
		CustomData:      nil,
	}
}

func TestNewNetworkConnectionProfileType(t *testing.T) {
	t.Parallel()

	vpn := must[VPNType](t)(NewVPNType(vpnFields(t)))
	apn := must[APNType](t)(NewAPNType(apnFields(t)))
	fields := networkProfileFields(t)
	fields.Vpn = &vpn
	fields.Apn = &apn

	profile := must[NetworkConnectionProfileType](t)(
		NewNetworkConnectionProfileType(fields),
	)
	if profile.OcppVersion() != OCPPVersionEnumTypeOCPP20 ||
		profile.OcppTransport() != OCPPTransportEnumTypeJSON ||
		profile.OcppCsmsUrl().Value() != "wss://csms.example/ocpp" ||
		profile.MessageTimeout() != mustInteger(t, testMessageTimeout) ||
		profile.SecurityProfile() != mustInteger(t, testSecurityProfile) ||
		profile.OcppInterface() != OCPPInterfaceEnumTypeWired0 ||
		profile.Vpn() == nil || profile.Apn() == nil ||
		profile.CustomData() != nil {
		t.Errorf(errAccessorsFmt, profile)
	}

	wantString(t, must[NetworkConnectionProfileType](t)(
		NewNetworkConnectionProfileType(networkProfileFields(t)),
	).String(),
		"NetworkConnectionProfileType{ocppVersion: OCPP20, "+
			"ocppTransport: JSON, ocppCsmsUrl: wss://csms.example/ocpp, "+
			"messageTimeout: 30, securityProfile: 2, ocppInterface: Wired0}")
}

func TestNewNetworkConnectionProfileType_Empty(t *testing.T) {
	t.Parallel()

	fields := networkProfileFields(t)
	fields.OcppVersion = ""
	fields.OcppTransport = ""
	fields.OcppInterface = ""
	fields.Vpn = &VPNType{}
	fields.Apn = &APNType{}

	_, err := NewNetworkConnectionProfileType(fields)
	requireFieldErrors(t, err, ErrEmptyValue,
		"ocppVersion", "ocppTransport", "ocppInterface",
		"vpn.type", "apn.apnAuthentication")
}

func TestNewNetworkConnectionProfileType_Invalid(t *testing.T) {
	t.Parallel()

	fields := networkProfileFields(t)
	fields.OcppVersion = testUnknownValue
	fields.OcppTransport = testUnknownValue
	fields.OcppInterface = testUnknownValue

	_, err := NewNetworkConnectionProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"ocppVersion", "ocppTransport", "ocppInterface")
}

func TestNewNetworkConnectionProfileType_SOAP(t *testing.T) {
	t.Parallel()

	fields := networkProfileFields(t)
	fields.OcppTransport = OCPPTransportEnumTypeSOAP

	_, err := NewNetworkConnectionProfileType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   ocppTransportField,
		Type:    "OCPPTransportEnumType",
		Value:   "SOAP",
		Rule:    soapRule,
		Section: "Enumerations 3.61",
		Err:     ErrInvalidValue,
	})
}
