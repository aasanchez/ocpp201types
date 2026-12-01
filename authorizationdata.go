package ocpp201types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationData)(nil)

// AuthorizationDataFields holds the validated fields of an
// [AuthorizationData] (section 2.4). Build each field with its own
// constructor; [NewAuthorizationData] checks them.
type AuthorizationDataFields struct {
	// IdTokenInfo is idTokenInfo, [IdTokenInfoType], 0..1 (section 2.27).
	// Spec: "Optional. Required when UpdateType is Full. This contains
	// information about authorization status, expiry and group id. For a
	// Differential update the following applies: If this element is
	// present, then this entry SHALL be added or updated in the Local
	// Authorization List. If this element is absent, the entry for this
	// IdToken in the Local Authorization List SHALL be deleted." Set it to
	// nil to leave the field absent.
	IdTokenInfo *IdTokenInfoType
	// IdToken is idToken, [IdTokenType], 1..1 (section 2.28). Spec:
	// "Required. This contains the identifier which needs to be stored for
	// authorization."
	IdToken IdTokenType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// AuthorizationData is the OCPP 2.0.1 class AuthorizationData: "Contains
// the identifier to use for authorization."
//
// Fields: idTokenInfo ([IdTokenInfoType], 0..1), idToken ([IdTokenType],
// 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value AuthorizationData{} is not valid: its idToken has no
// type.
//
// Not checked: "Required when UpdateType is Full". UpdateType is a field of
// SendLocalListRequest, so the message checks this rule, not the type.
//
// AuthorizationData holds an [IdTokenType], which holds a list, so == does
// not compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.4
// AuthorizationData.
type AuthorizationData struct {
	idTokenInfo *IdTokenInfoType
	idToken     IdTokenType
	customData  *CustomDataType
}

// NewAuthorizationData creates a new [AuthorizationData] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - IdTokenInfo, when set, meets the rules of [IdTokenInfoType]. The zero
//     value IdTokenInfoType{} does not. The Field of each error starts with
//     "idTokenInfo.".
//   - IdToken meets the rules of [IdTokenType] (section 2.28). The zero
//     value IdTokenType{} does not: its type is required. The Field of
//     each error starts with "idToken.".
func NewAuthorizationData(
	fields AuthorizationDataFields,
) (AuthorizationData, error) {
	data := AuthorizationData{
		idTokenInfo: copyPointer(fields.IdTokenInfo),
		idToken:     fields.IdToken,
		customData:  copyPointer(fields.CustomData),
	}

	err := errors.Join(
		optionalClass("idTokenInfo", data.idTokenInfo),
		inField("idToken", data.idToken.validate()),
	)
	if err != nil {
		return AuthorizationData{}, err
	}

	return data, nil
}

// IdTokenInfo returns a copy of idTokenInfo (section 2.4), or nil if the
// field is absent.
func (a AuthorizationData) IdTokenInfo() *IdTokenInfoType {
	return copyPointer(a.idTokenInfo)
}

// IdToken returns idToken (section 2.4).
func (a AuthorizationData) IdToken() IdTokenType {
	return a.idToken
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a AuthorizationData) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [AuthorizationData] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	AuthorizationData{idTokenInfo: IdTokenInfoType{status: Accepted},
//		idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}}
//
// The format may change between releases; do not parse it.
func (a AuthorizationData) String() string {
	text := newClassText("AuthorizationData")
	addOptional(text, "idTokenInfo", a.idTokenInfo)
	text.add("idToken", a.idToken.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
