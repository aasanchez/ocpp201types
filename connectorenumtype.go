package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectorEnumType("")

// ConnectorEnumType is the OCPP 2.0.1 enumeration ConnectorEnumType: "Allowed
// values of ConnectorCode."
//
// Part 2 adds this note: "This enumeration does not attempt to include every
// possible power connector type worldwide as an individual type, but to
// specifically define those that are known to be in use (or likely to be in
// use) in the Charging Stations using the OCPP protocol. In particular, many
// of the very large number of domestic electrical sockets designs in use in
// many countries are excluded, unless there is evidence that they are or are
// likely to be approved for use on Charging Stations in some jurisdictions
// (e.g. as secondary connectors for charging light EVs such as electric
// scooters). These light connector types can be represented with the
// enumeration value Other1PhMax16A. Similarly, any single phase connector not
// otherwise enumerated that is rated for 16A or over should be reported as
// Other1PhOver16A. All 3 phase connector types not explicitly enumerated
// should be represented as Other3Ph."
//
// Part 2 says that ConnectorEnumType is used by:
// reserveNow:ReserveNowRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.22
// ConnectorEnumType.
type ConnectorEnumType string

// [ConnectorEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.22.
const (
	// ConnectorEnumTypeCCCS1 is "cCCS1": "Combined Charging System 1 (captive
	// cabled) a.k.a. Combo 1"
	ConnectorEnumTypeCCCS1 ConnectorEnumType = "cCCS1"
	// ConnectorEnumTypeCCCS2 is "cCCS2": "Combined Charging System 2 (captive
	// cabled) a.k.a. Combo 2"
	ConnectorEnumTypeCCCS2 ConnectorEnumType = "cCCS2"
	// ConnectorEnumTypeCG105 is "cG105": "JARI G105-1993 (captive cabled)
	// a.k.a. CHAdeMO"
	ConnectorEnumTypeCG105 ConnectorEnumType = "cG105"
	// ConnectorEnumTypeCTesla is "cTesla": "Tesla Connector (captive cabled)"
	ConnectorEnumTypeCTesla ConnectorEnumType = "cTesla"
	// ConnectorEnumTypeCType1 is "cType1": "IEC62196-2 Type 1 connector
	// (captive cabled) a.k.a. J1772"
	ConnectorEnumTypeCType1 ConnectorEnumType = "cType1"
	// ConnectorEnumTypeCType2 is "cType2": "IEC62196-2 Type 2 connector
	// (captive cabled) a.k.a. Mennekes connector"
	ConnectorEnumTypeCType2 ConnectorEnumType = "cType2"
	// ConnectorEnumTypeS3091P16A is "s309-1P-16A": "16A 1 phase IEC60309
	// socket"
	ConnectorEnumTypeS3091P16A ConnectorEnumType = "s309-1P-16A"
	// ConnectorEnumTypeS3091P32A is "s309-1P-32A": "32A 1 phase IEC60309
	// socket"
	ConnectorEnumTypeS3091P32A ConnectorEnumType = "s309-1P-32A"
	// ConnectorEnumTypeS3093P16A is "s309-3P-16A": "16A 3 phase IEC60309
	// socket"
	ConnectorEnumTypeS3093P16A ConnectorEnumType = "s309-3P-16A"
	// ConnectorEnumTypeS3093P32A is "s309-3P-32A": "32A 3 phase IEC60309
	// socket"
	ConnectorEnumTypeS3093P32A ConnectorEnumType = "s309-3P-32A"
	// ConnectorEnumTypeSBS1361 is "sBS1361": "UK domestic socket a.k.a.
	// 13Amp"
	ConnectorEnumTypeSBS1361 ConnectorEnumType = "sBS1361"
	// ConnectorEnumTypeSCEE77 is "sCEE-7-7": "CEE 7/7 16A socket. May
	// represent 7/4 & 7/5 a.k.a Schuko"
	ConnectorEnumTypeSCEE77 ConnectorEnumType = "sCEE-7-7"
	// ConnectorEnumTypeSType2 is "sType2": "IEC62196-2 Type 2 socket a.k.a.
	// Mennekes connector"
	ConnectorEnumTypeSType2 ConnectorEnumType = "sType2"
	// ConnectorEnumTypeSType3 is "sType3": "IEC62196-2 Type 2 socket a.k.a.
	// Scame"
	ConnectorEnumTypeSType3 ConnectorEnumType = "sType3"
	// ConnectorEnumTypeOther1PhMax16A is "Other1PhMax16A": "Other single
	// phase (domestic) sockets not mentioned above, rated at no more than
	// 16A. CEE7/17, AS3112, NEMA 5-15, NEMA 5-20, JISC8303, TIS166, SI 32,
	// CPCS-CCC, SEV1011, etc."
	ConnectorEnumTypeOther1PhMax16A ConnectorEnumType = "Other1PhMax16A"
	// ConnectorEnumTypeOther1PhOver16A is "Other1PhOver16A": "Other single
	// phase sockets not mentioned above (over 16A)"
	ConnectorEnumTypeOther1PhOver16A ConnectorEnumType = "Other1PhOver16A"
	// ConnectorEnumTypeOther3Ph is "Other3Ph": "Other 3 phase sockets not
	// mentioned above. NEMA14-30, NEMA14-50."
	ConnectorEnumTypeOther3Ph ConnectorEnumType = "Other3Ph"
	// ConnectorEnumTypePan is "Pan": "Pantograph connector"
	ConnectorEnumTypePan ConnectorEnumType = "Pan"
	// ConnectorEnumTypeWInductive is "wInductive": "Wireless inductively
	// coupled connection (generic)"
	ConnectorEnumTypeWInductive ConnectorEnumType = "wInductive"
	// ConnectorEnumTypeWResonant is "wResonant": "Wireless resonant coupled
	// connection (generic)"
	ConnectorEnumTypeWResonant ConnectorEnumType = "wResonant"
	// ConnectorEnumTypeUndetermined is "Undetermined": "Yet to be determined
	// (e.g. before plugged in)"
	ConnectorEnumTypeUndetermined ConnectorEnumType = "Undetermined"
	// ConnectorEnumTypeUnknown is "Unknown": "Unknown; not determinable"
	ConnectorEnumTypeUnknown ConnectorEnumType = "Unknown"
)

// IsValid reports whether the value is one of the [ConnectorEnumType] values
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.22.
func (c ConnectorEnumType) IsValid() bool {
	switch c {
	case ConnectorEnumTypeCCCS1,
		ConnectorEnumTypeCCCS2,
		ConnectorEnumTypeCG105,
		ConnectorEnumTypeCTesla,
		ConnectorEnumTypeCType1,
		ConnectorEnumTypeCType2,
		ConnectorEnumTypeS3091P16A,
		ConnectorEnumTypeS3091P32A,
		ConnectorEnumTypeS3093P16A,
		ConnectorEnumTypeS3093P32A,
		ConnectorEnumTypeSBS1361,
		ConnectorEnumTypeSCEE77,
		ConnectorEnumTypeSType2,
		ConnectorEnumTypeSType3,
		ConnectorEnumTypeOther1PhMax16A,
		ConnectorEnumTypeOther1PhOver16A,
		ConnectorEnumTypeOther3Ph,
		ConnectorEnumTypePan,
		ConnectorEnumTypeWInductive,
		ConnectorEnumTypeWResonant,
		ConnectorEnumTypeUndetermined,
		ConnectorEnumTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectorEnumType) String() string {
	return string(c)
}

// ParseConnectorEnumType returns the [ConnectorEnumType] whose value is
// exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations,
// section 3.22. The match is case-sensitive and input is not trimmed. For
// example, ParseConnectorEnumType("cCCS1") returns ConnectorEnumTypeCCCS1,
// but ParseConnectorEnumType("cccs1") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ConnectorEnumType values of section 3.22.
func ParseConnectorEnumType(
	input string,
) (ConnectorEnumType, error) {
	return parseEnum[ConnectorEnumType](
		input,
		"ConnectorEnumType",
		"Enumerations 3.22",
	)
}
