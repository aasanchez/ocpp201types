package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*APNType)(nil)

const (
	// apnSection is the section of Part 2 that defines APNType.
	apnSection = "Datatypes 2.3"
	// apnAuthenticationSection is the section of APNAuthenticationEnumType.
	apnAuthenticationSection = "Enumerations 3.1"
	// apnAuthenticationType is the spec name of APNAuthenticationEnumType.
	apnAuthenticationType = "APNAuthenticationEnumType"
	// apnAuthenticationRule is the description of apnAuthentication in
	// section 2.3.
	apnAuthenticationRule = "Required. Authentication method."
)

// APNTypeFields holds the validated fields of an [APNType] (section 2.3).
// Build each field with its own constructor; [NewAPNType] checks them.
type APNTypeFields struct {
	// Apn is apn, string[0..512], 1..1. Spec: "Required. The Access Point
	// Name as an URL."
	Apn String512
	// ApnUserName is apnUserName, string[0..20], 0..1. Spec: "Optional. APN
	// username." Set it to nil to leave the field absent.
	ApnUserName *String20
	// ApnPassword is apnPassword, string[0..20], 0..1. Spec: "Optional. APN
	// Password." Set it to nil to leave the field absent.
	ApnPassword *String20
	// SimPin is simPin, integer, 0..1. Spec: "Optional. SIM card pin code."
	// Set it to nil to leave the field absent.
	SimPin *Integer
	// PreferredNetwork is preferredNetwork, identifierString[0..6], 0..1.
	// Spec: "Optional. Preferred network, written as MCC and MNC
	// concatenated. See note." Set it to nil to leave the field absent.
	PreferredNetwork *IdentifierString6
	// UseOnlyPreferredNetwork is useOnlyPreferredNetwork, boolean, 0..1.
	// Spec: "Optional. Default: false. Use only the preferred Network, do
	// not dial in when not available. See Note." Set it to nil to leave the
	// field absent.
	UseOnlyPreferredNetwork *bool
	// ApnAuthentication is apnAuthentication, [APNAuthenticationEnumType],
	// 1..1 (section 3.1). Spec: "Required. Authentication method."
	ApnAuthentication APNAuthenticationEnumType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// APNType is the OCPP 2.0.1 class APNType: "Collection of configuration
// data needed to make a data-connection over a cellular network."
//
// Fields: apn (string[0..512], 1..1), apnUserName (string[0..20], 0..1),
// apnPassword (string[0..20], 0..1), simPin (integer, 0..1),
// preferredNetwork (identifierString[0..6], 0..1), useOnlyPreferredNetwork
// (boolean, 0..1), apnAuthentication ([APNAuthenticationEnumType], 1..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value APNType{} is not valid: it has no apnAuthentication.
//
// Do not compare two APNType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.3 APNType.
type APNType struct {
	apn                     String512
	apnUserName             *String20
	apnPassword             *String20
	simPin                  *Integer
	preferredNetwork        *IdentifierString6
	useOnlyPreferredNetwork *bool
	apnAuthentication       APNAuthenticationEnumType
	customData              *CustomDataType
}

// NewAPNType creates a new [APNType] from validated fields.
//
// It returns a [*ValidationError] for the field "apnAuthentication" if:
//   - ApnAuthentication is not an [APNAuthenticationEnumType] value
//     (sections 2.3 and 3.1): "Required". An empty value wraps
//     [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
func NewAPNType(fields APNTypeFields) (APNType, error) {
	apn := APNType{
		apn:                     fields.Apn,
		apnUserName:             copyPointer(fields.ApnUserName),
		apnPassword:             copyPointer(fields.ApnPassword),
		simPin:                  copyPointer(fields.SimPin),
		preferredNetwork:        copyPointer(fields.PreferredNetwork),
		useOnlyPreferredNetwork: copyPointer(fields.UseOnlyPreferredNetwork),
		apnAuthentication:       fields.ApnAuthentication,
		customData:              copyPointer(fields.CustomData),
	}

	err := apn.validate()
	if err != nil {
		return APNType{}, err
	}

	return apn, nil
}

// Apn returns apn (section 2.3).
func (a APNType) Apn() String512 {
	return a.apn
}

// ApnUserName returns a copy of apnUserName (section 2.3), or nil if the
// field is absent.
func (a APNType) ApnUserName() *String20 {
	return copyPointer(a.apnUserName)
}

// ApnPassword returns a copy of apnPassword (section 2.3), or nil if the
// field is absent.
func (a APNType) ApnPassword() *String20 {
	return copyPointer(a.apnPassword)
}

// SimPin returns a copy of simPin (section 2.3), or nil if the field is
// absent.
func (a APNType) SimPin() *Integer {
	return copyPointer(a.simPin)
}

// PreferredNetwork returns a copy of preferredNetwork (section 2.3), or nil
// if the field is absent.
func (a APNType) PreferredNetwork() *IdentifierString6 {
	return copyPointer(a.preferredNetwork)
}

// UseOnlyPreferredNetwork returns a copy of useOnlyPreferredNetwork
// (section 2.3), or nil if the field is absent. The spec default is false.
func (a APNType) UseOnlyPreferredNetwork() *bool {
	return copyPointer(a.useOnlyPreferredNetwork)
}

// ApnAuthentication returns apnAuthentication (section 2.3).
func (a APNType) ApnAuthentication() APNAuthenticationEnumType {
	return a.apnAuthentication
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a APNType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [APNType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. It hides
// the values of apnPassword and simPin. For example:
//
//	APNType{apn: internet.example, apnPassword: [hidden],
//		apnAuthentication: AUTO}
//
// The format may change between releases; do not parse it.
func (a APNType) String() string {
	text := newClassText("APNType")
	text.add("apn", a.apn.String())
	addOptional(text, "apnUserName", a.apnUserName)
	addOptionalSecret(text, "apnPassword", a.apnPassword)
	addOptionalSecret(text, "simPin", a.simPin)
	addOptional(text, "preferredNetwork", a.preferredNetwork)
	addOptionalBool(text, "useOnlyPreferredNetwork", a.useOnlyPreferredNetwork)
	text.add("apnAuthentication", a.apnAuthentication.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}

// validate reports whether the [APNType] meets the rules of sections 2.3
// and 3.1. It returns nil for every value from [NewAPNType]. For the zero
// value APNType{}, it returns the *ValidationError of apnAuthentication,
// which wraps [ErrEmptyValue]. validate never panics.
func (a APNType) validate() error {
	return requiredEnum(
		"apnAuthentication",
		apnAuthenticationType,
		a.apnAuthentication,
		apnAuthenticationRule,
		apnSection,
		apnAuthenticationSection,
	)
}
