package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = IdTokenEnumType("")

// IdTokenEnumType is the OCPP 2.0.1 enumeration IdTokenEnumType: "Allowable
// values of the IdTokenType field."
//
// IdTokenEnumType is used by the type field of [IdTokenType] (section 2.28).
//
// [NewIdTokenType] checks the rule of NoAuthorization: the idToken field is
// empty. The formats that ISO14443 and ISO15693 describe (4, 7 or 8 bytes in
// hexadecimal) are not checked: the spec describes the value, it does not
// state a rule for the idToken field.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.43
// IdTokenEnumType.
type IdTokenEnumType string

// [IdTokenEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.43.
const (
	// IdTokenEnumTypeCentral is "Central": "A centrally, in the CSMS (or
	// other server) generated id (for example used for a remotely started
	// transaction that is activated by SMS). No format defined, might be a
	// UUID."
	IdTokenEnumTypeCentral IdTokenEnumType = "Central"
	// IdTokenEnumTypeEMAID is "eMAID": "Electro-mobility account id as
	// defined in ISO 15118"
	IdTokenEnumTypeEMAID IdTokenEnumType = "eMAID"
	// IdTokenEnumTypeISO14443 is "ISO14443": "ISO 14443 UID of RFID card. It
	// is represented as an array of 4 or 7 bytes in hexadecimal
	// representation."
	IdTokenEnumTypeISO14443 IdTokenEnumType = "ISO14443"
	// IdTokenEnumTypeISO15693 is "ISO15693": "ISO 15693 UID of RFID card. It
	// is represented as an array of 8 bytes in hexadecimal representation."
	IdTokenEnumTypeISO15693 IdTokenEnumType = "ISO15693"
	// IdTokenEnumTypeKeyCode is "KeyCode": "User use a private key-code to
	// authorize a charging transaction. For example: Pin-code."
	IdTokenEnumTypeKeyCode IdTokenEnumType = "KeyCode"
	// IdTokenEnumTypeLocal is "Local": "A locally generated id (e.g. internal
	// id created by the Charging Station). No format defined, might be a
	// UUID"
	IdTokenEnumTypeLocal IdTokenEnumType = "Local"
	// IdTokenEnumTypeMacAddress is "MacAddress": "The MacAddress of the EVCC
	// (Electric Vehicle Communication Controller) that is connected to the
	// EVSE. This is used as a token type when the MAC address is used for
	// authorization ("Autocharge")."
	IdTokenEnumTypeMacAddress IdTokenEnumType = "MacAddress"
	// IdTokenEnumTypeNoAuthorization is "NoAuthorization": "Transaction is
	// started and no authorization possible. Charging Station only has a
	// start button or mechanical key etc. IdToken field SHALL be left empty."
	IdTokenEnumTypeNoAuthorization IdTokenEnumType = "NoAuthorization"
)

// IsValid reports whether the value is one of the [IdTokenEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.43.
func (i IdTokenEnumType) IsValid() bool {
	switch i {
	case IdTokenEnumTypeCentral,
		IdTokenEnumTypeEMAID,
		IdTokenEnumTypeISO14443,
		IdTokenEnumTypeISO15693,
		IdTokenEnumTypeKeyCode,
		IdTokenEnumTypeLocal,
		IdTokenEnumTypeMacAddress,
		IdTokenEnumTypeNoAuthorization:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i IdTokenEnumType) String() string {
	return string(i)
}

// ParseIdTokenEnumType returns the [IdTokenEnumType] whose value is exactly
// input, as spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section
// 3.43. The match is case-sensitive and input is not trimmed. For example,
// ParseIdTokenEnumType("Central") returns IdTokenEnumTypeCentral, but
// ParseIdTokenEnumType("central") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     IdTokenEnumType values of section 3.43.
func ParseIdTokenEnumType(
	input string,
) (IdTokenEnumType, error) {
	return parseEnum[IdTokenEnumType](
		input,
		"IdTokenEnumType",
		"Enumerations 3.43",
	)
}
