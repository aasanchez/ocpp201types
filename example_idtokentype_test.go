//go:build !functional && !integration

package ocpp201types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewIdTokenType builds the IdTokenType of an RFID card.
func ExampleNewIdTokenType() {
	idToken, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	token, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           types.IdTokenEnumTypeISO14443,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(token)
	// Output:
	// IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewIdTokenType_noAuthorization shows the rule of NoAuthorization
// (section 3.43): "IdToken field SHALL be left empty."
func ExampleNewIdTokenType_noAuthorization() {
	idToken, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           types.IdTokenEnumTypeNoAuthorization,
		AdditionalInfo: nil,
		CustomData:     nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// idToken Enumerations 3.43
}

// ExampleParseIdTokenEnumType converts the text of a message to an
// IdTokenEnumType. The match is case-sensitive.
func ExampleParseIdTokenEnumType() {
	tokenType, err := types.ParseIdTokenEnumType("eMAID")
	fmt.Println(tokenType == types.IdTokenEnumTypeEMAID, err)

	_, err = types.ParseIdTokenEnumType("EMAID")
	fmt.Println(err)
	// Output:
	// true <nil>
	// invalid value (5 bytes): not a value of the IdTokenEnumType enumeration (IdTokenEnumType, OCPP 2.0.1 Part 2 Enumerations 3.43)
}
