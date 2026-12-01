package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*NetworkConnectionProfileType)(nil)

const (
	// networkProfileSection is the section of Part 2 that defines
	// NetworkConnectionProfileType.
	networkProfileSection = "Datatypes 2.35"
	// ocppVersionSection is the section of OCPPVersionEnumType.
	ocppVersionSection = "Enumerations 3.62"
	// ocppVersionType is the spec name of OCPPVersionEnumType.
	ocppVersionType = "OCPPVersionEnumType"
	// ocppVersionRule is the description of ocppVersion in section 2.35.
	ocppVersionRule = "Required. Defines the OCPP version used for this " +
		"communication function."
	// ocppTransportSection is the section of OCPPTransportEnumType.
	ocppTransportSection = "Enumerations 3.61"
	// ocppTransportField is the spec name of the field ocppTransport.
	ocppTransportField = "ocppTransport"
	// ocppTransportType is the spec name of OCPPTransportEnumType.
	ocppTransportType = "OCPPTransportEnumType"
	// ocppTransportRule is the description of ocppTransport in section
	// 2.35.
	ocppTransportRule = "Required. Defines the transport protocol (e.g. " +
		"SOAP or JSON). Note: SOAP is not supported in OCPP 2.0, but is " +
		"supported by other versions of OCPP."
	// soapRule is the sentence of section 3.61 that excludes SOAP.
	soapRule = "SOAP is currently not a valid value for OCPP 2.0."
	// ocppInterfaceSection is the section of OCPPInterfaceEnumType.
	ocppInterfaceSection = "Enumerations 3.60"
	// ocppInterfaceType is the spec name of OCPPInterfaceEnumType.
	ocppInterfaceType = "OCPPInterfaceEnumType"
	// ocppInterfaceRule is the description of ocppInterface in section
	// 2.35.
	ocppInterfaceRule = "Required. Applicable Network Interface."
)

// NetworkConnectionProfileTypeFields holds the validated fields of a
// [NetworkConnectionProfileType] (section 2.35). Build each field with its
// own constructor; [NewNetworkConnectionProfileType] checks them.
type NetworkConnectionProfileTypeFields struct {
	// OcppVersion is ocppVersion, [OCPPVersionEnumType], 1..1 (section
	// 3.62). Spec: "Required. Defines the OCPP version used for this
	// communication function. This field is ignored, since the OCPP version
	// to use is determined during the websocket handshake."
	OcppVersion OCPPVersionEnumType
	// OcppTransport is ocppTransport, [OCPPTransportEnumType], 1..1
	// (section 3.61). Spec: "Required. Defines the transport protocol (e.g.
	// SOAP or JSON). Note: SOAP is not supported in OCPP 2.0, but is
	// supported by other versions of OCPP."
	OcppTransport OCPPTransportEnumType
	// OcppCsmsUrl is ocppCsmsUrl, string[0..512], 1..1. Spec: "Required. URL
	// of the CSMS(s) that this Charging Station communicates with, without
	// the Charging Station identity part. The SecurityCtrlr.Identity field
	// is appended to ocppCsmsUrl to provide the full websocket URL."
	OcppCsmsUrl String512
	// MessageTimeout is messageTimeout, integer, 1..1. Spec: "Required.
	// Duration in seconds before a message send by the Charging Station via
	// this network connection times- out. The best setting depends on the
	// underlying network and response times of the CSMS. If you are looking
	// for a some guideline: use 30 seconds as a starting point."
	MessageTimeout Integer
	// SecurityProfile is securityProfile, integer, 1..1. Spec: "Required.
	// This field specifies the security profile used when connecting to the
	// CSMS with this NetworkConnectionProfile."
	SecurityProfile Integer
	// OcppInterface is ocppInterface, [OCPPInterfaceEnumType], 1..1
	// (section 3.60). Spec: "Required. Applicable Network Interface.
	// Charging Station is allowed to use a different network interface to
	// connect if the given one does not work"
	OcppInterface OCPPInterfaceEnumType
	// Vpn is vpn, [VPNType], 0..1 (section 2.54). Spec: "Optional. Settings
	// to be used to set up the VPN connection" Set it to nil to leave the
	// field absent.
	Vpn *VPNType
	// Apn is apn, [APNType], 0..1 (section 2.3). Spec: "Optional. Collection
	// of configuration data needed to make a data-connection over a cellular
	// network." Set it to nil to leave the field absent.
	Apn *APNType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// NetworkConnectionProfileType is the OCPP 2.0.1 class
// NetworkConnectionProfileType: "The NetworkConnectionProfile defines the
// functional and technical parameters of a communication link."
//
// Fields: ocppVersion ([OCPPVersionEnumType], 1..1), ocppTransport
// ([OCPPTransportEnumType], 1..1), ocppCsmsUrl (string[0..512], 1..1),
// messageTimeout (integer, 1..1), securityProfile (integer, 1..1),
// ocppInterface ([OCPPInterfaceEnumType], 1..1), vpn ([VPNType], 0..1),
// apn ([APNType], 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value NetworkConnectionProfileType{} is not valid: it has no
// ocppVersion, ocppTransport or ocppInterface.
//
// Do not compare two NetworkConnectionProfileType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.35
// NetworkConnectionProfileType.
type NetworkConnectionProfileType struct {
	ocppVersion     OCPPVersionEnumType
	ocppTransport   OCPPTransportEnumType
	ocppCsmsUrl     String512
	messageTimeout  Integer
	securityProfile Integer
	ocppInterface   OCPPInterfaceEnumType
	vpn             *VPNType
	apn             *APNType
	customData      *CustomDataType
}

// NewNetworkConnectionProfileType creates a new
// [NetworkConnectionProfileType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - OcppVersion, OcppTransport and OcppInterface are "Required" and are
//     values of their enumerations (sections 2.35, 3.62, 3.61 and 3.60).
//     An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - OcppTransport is not SOAP. Section 3.61: "SOAP is currently not a
//     valid value for OCPP 2.0." The error wraps ErrInvalidValue.
//   - Vpn, when set, has a type, as in the zero value VPNType{} (sections
//     2.54 and 3.88). The Field of the error is "vpn.type". Build Vpn with
//     [NewVPNType].
//   - Apn, when set, has an apnAuthentication, as in the zero value
//     APNType{} (sections 2.3 and 3.1). The Field of the error is
//     "apn.apnAuthentication". Build Apn with [NewAPNType].
//
// The spec states no rule on messageTimeout or securityProfile, so they
// are not checked.
func NewNetworkConnectionProfileType(
	fields NetworkConnectionProfileTypeFields,
) (NetworkConnectionProfileType, error) {
	profile := NetworkConnectionProfileType{
		ocppVersion:     fields.OcppVersion,
		ocppTransport:   fields.OcppTransport,
		ocppCsmsUrl:     fields.OcppCsmsUrl,
		messageTimeout:  fields.MessageTimeout,
		securityProfile: fields.SecurityProfile,
		ocppInterface:   fields.OcppInterface,
		vpn:             copyPointer(fields.Vpn),
		apn:             copyPointer(fields.Apn),
		customData:      copyPointer(fields.CustomData),
	}

	err := profile.validate()
	if err != nil {
		return NetworkConnectionProfileType{}, err
	}

	return profile, nil
}

// OcppVersion returns ocppVersion (section 2.35).
func (n NetworkConnectionProfileType) OcppVersion() OCPPVersionEnumType {
	return n.ocppVersion
}

// OcppTransport returns ocppTransport (section 2.35).
func (n NetworkConnectionProfileType) OcppTransport() OCPPTransportEnumType {
	return n.ocppTransport
}

// OcppCsmsUrl returns ocppCsmsUrl (section 2.35).
func (n NetworkConnectionProfileType) OcppCsmsUrl() String512 {
	return n.ocppCsmsUrl
}

// MessageTimeout returns messageTimeout (section 2.35).
func (n NetworkConnectionProfileType) MessageTimeout() Integer {
	return n.messageTimeout
}

// SecurityProfile returns securityProfile (section 2.35).
func (n NetworkConnectionProfileType) SecurityProfile() Integer {
	return n.securityProfile
}

// OcppInterface returns ocppInterface (section 2.35).
func (n NetworkConnectionProfileType) OcppInterface() OCPPInterfaceEnumType {
	return n.ocppInterface
}

// Vpn returns a copy of vpn (section 2.35), or nil if the field is absent.
func (n NetworkConnectionProfileType) Vpn() *VPNType {
	return copyPointer(n.vpn)
}

// Apn returns a copy of apn (section 2.35), or nil if the field is absent.
func (n NetworkConnectionProfileType) Apn() *APNType {
	return copyPointer(n.apn)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (n NetworkConnectionProfileType) CustomData() *CustomDataType {
	return copyPointer(n.customData)
}

// String returns a text form of the [NetworkConnectionProfileType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. For example:
//
//	NetworkConnectionProfileType{ocppVersion: OCPP20, ocppTransport: JSON,
//		ocppCsmsUrl: wss://csms.example/ocpp, messageTimeout: 30,
//		securityProfile: 2, ocppInterface: Wired0}
//
// The format may change between releases; do not parse it.
func (n NetworkConnectionProfileType) String() string {
	text := newClassText("NetworkConnectionProfileType")
	text.add("ocppVersion", n.ocppVersion.String())
	text.add(ocppTransportField, n.ocppTransport.String())
	text.add("ocppCsmsUrl", n.ocppCsmsUrl.String())
	text.add("messageTimeout", n.messageTimeout.String())
	text.add("securityProfile", n.securityProfile.String())
	text.add("ocppInterface", n.ocppInterface.String())
	addOptional(text, "vpn", n.vpn)
	addOptional(text, "apn", n.apn)
	addOptional(text, "customData", n.customData)

	return text.String()
}

// validate reports whether the [NetworkConnectionProfileType] meets the
// rules of section 2.35 and of the sections of its fields. It returns nil
// for every value from [NewNetworkConnectionProfileType]. validate never
// panics.
func (n NetworkConnectionProfileType) validate() error {
	errs := []error{
		requiredEnum(
			"ocppVersion",
			ocppVersionType,
			n.ocppVersion,
			ocppVersionRule,
			networkProfileSection,
			ocppVersionSection,
		),
		requiredEnum(
			ocppTransportField,
			ocppTransportType,
			n.ocppTransport,
			ocppTransportRule,
			networkProfileSection,
			ocppTransportSection,
		),
	}

	if n.ocppTransport == OCPPTransportEnumTypeSOAP {
		errs = append(errs, invalidValue(
			ocppTransportField,
			ocppTransportType,
			string(n.ocppTransport),
			soapRule,
			ocppTransportSection,
		))
	}

	errs = append(errs,
		requiredEnum(
			"ocppInterface",
			ocppInterfaceType,
			n.ocppInterface,
			ocppInterfaceRule,
			networkProfileSection,
			ocppInterfaceSection,
		),
		optionalClass("vpn", n.vpn),
		optionalClass("apn", n.apn),
	)

	return errors.Join(errs...)
}
