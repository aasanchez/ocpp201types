//go:build !functional && !integration

package ocpp201types

import "testing"

// testIdToken is an idToken of a type ISO14443 card.
const testIdToken = "04A1B2C3"

// idTokenFields returns the fields of an IdTokenType with idToken and
// tokenType.
func idTokenFields(
	t *testing.T,
	idToken string,
	tokenType IdTokenEnumType,
) IdTokenTypeFields {
	t.Helper()

	return IdTokenTypeFields{
		IdToken: must[IdentifierString36](t)(
			NewIdentifierString36(idToken),
		),
		Type:           tokenType,
		AdditionalInfo: nil,
		CustomData:     nil,
	}
}

func TestNewIdTokenType(t *testing.T) {
	t.Parallel()

	info := NewAdditionalInfoType(AdditionalInfoTypeFields{
		AdditionalIdToken: IdentifierString36{},
		Type:              String50{},
		CustomData:        nil,
	})
	fields := idTokenFields(t, testIdToken, IdTokenEnumTypeISO14443)
	fields.AdditionalInfo = []AdditionalInfoType{info}

	idToken := must[IdTokenType](t)(NewIdTokenType(fields))

	fields.AdditionalInfo[firstIndex] = AdditionalInfoType{}
	returned := idToken.AdditionalInfo()
	returned[firstIndex] = AdditionalInfoType{}

	if idToken.IdToken().Value() != testIdToken ||
		idToken.Type() != IdTokenEnumTypeISO14443 ||
		len(idToken.AdditionalInfo()) != oneItem ||
		idToken.AdditionalInfo()[firstIndex].String() != info.String() ||
		idToken.CustomData() != nil {
		t.Errorf(errAccessorsFmt, idToken)
	}

	wantString(t, idToken.String(),
		"IdTokenType{idToken: 04A1B2C3, type: ISO14443, "+
			"additionalInfo: [1 item]}")
}

func TestNewIdTokenType_EmptyAdditionalInfo(t *testing.T) {
	t.Parallel()

	fields := idTokenFields(t, testIdToken, IdTokenEnumTypeLocal)
	fields.AdditionalInfo = []AdditionalInfoType{}

	idToken := must[IdTokenType](t)(NewIdTokenType(fields))
	if idToken.AdditionalInfo() != nil {
		t.Errorf(ErrorMethodMismatch, "AdditionalInfo()", "[]", nil)
	}
}

func TestNewIdTokenType_Type(t *testing.T) {
	t.Parallel()

	_, err := NewIdTokenType(idTokenFields(t, testIdToken, ""))
	requireFieldErrors(t, err, ErrEmptyValue, "type")

	_, err = NewIdTokenType(idTokenFields(t, testIdToken, testUnknownValue))
	requireFieldErrors(t, err, ErrInvalidValue, "type")
}

func TestNewIdTokenType_NoAuthorization(t *testing.T) {
	t.Parallel()

	_, err := NewIdTokenType(
		idTokenFields(t, "", IdTokenEnumTypeNoAuthorization),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = NewIdTokenType(
		idTokenFields(t, testIdToken, IdTokenEnumTypeNoAuthorization),
	)
	requireValidationError(t, err, ValidationError{
		Field:   "idToken",
		Type:    "identifierString[0..36]",
		Value:   testIdToken,
		Rule:    noAuthorizationRule,
		Section: idTokenEnumSection,
		Err:     ErrInvalidValue,
	})
}
