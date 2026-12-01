package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdTokenType)(nil)

//nolint:gosec // Spec names and rules, not credentials.
const (
	// idTokenSection is the section of Part 2 that defines IdTokenType.
	idTokenSection = "Datatypes 2.28"
	// idTokenEnumSection is the section of IdTokenEnumType.
	idTokenEnumSection = "Enumerations 3.43"
	// idTokenEnumType is the spec name of IdTokenEnumType.
	idTokenEnumType = "IdTokenEnumType"
	// idTokenTypeRule is the description of type in section 2.28.
	idTokenTypeRule = "Required. Enumeration of possible idToken types."
	// noAuthorizationRule is the description of the value NoAuthorization
	// in section 3.43. It states the rule on idToken.
	noAuthorizationRule = "Transaction is started and no authorization " +
		"possible. Charging Station only has a start button or " +
		"mechanical key etc. IdToken field SHALL be left empty."
)

// IdTokenTypeFields holds the validated fields of an [IdTokenType]
// (section 2.28). Build each field with its own constructor;
// [NewIdTokenType] checks them.
type IdTokenTypeFields struct {
	// IdToken is idToken, identifierString[0..36], 1..1. Spec: "Required.
	// IdToken is case insensitive. Might hold the hidden id of an RFID tag,
	// but can for example also contain a UUID."
	IdToken IdentifierString36
	// Type is type, [IdTokenEnumType], 1..1 (section 3.43). Spec:
	// "Required. Enumeration of possible idToken types."
	Type IdTokenEnumType
	// AdditionalInfo is additionalInfo, [AdditionalInfoType], 0..*. Spec:
	// "Optional. AdditionalInfo can be used to send extra information which
	// can be validated by the CSMS in addition to the regular authorization
	// with IdToken. AdditionalInfo contains one or more custom types, which
	// need to be agreed upon by all parties involved. When AdditionalInfo is
	// NOT implemented or a not supported AdditionalInfo.type is used, the
	// CSMS/Charging Station MAY ignore the AdditionalInfo." Set it to nil to
	// leave the field absent; an empty list also leaves it absent.
	AdditionalInfo []AdditionalInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// IdTokenType is the OCPP 2.0.1 class IdTokenType: "Contains a case
// insensitive identifier to use for the authorization and the type of
// authorization to support multiple forms of identifiers."
//
// Fields: idToken (identifierString[0..36], 1..1), type ([IdTokenEnumType],
// 1..1), additionalInfo ([AdditionalInfoType], 0..*) and customData
// ([CustomDataType], 0..1).
//
// The zero value IdTokenType{} is not valid: it has no type.
//
// IdTokenType holds a list (additionalInfo), so == does not compile for it.
// Compare the accessors one by one, with Equal for idToken, which is
// case-insensitive.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.28 IdTokenType.
type IdTokenType struct {
	idToken        IdentifierString36
	typ            IdTokenEnumType
	additionalInfo []AdditionalInfoType
	customData     *CustomDataType
}

// NewIdTokenType creates a new [IdTokenType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Type is "Required" and is an [IdTokenEnumType] value (sections 2.28
//     and 3.43). An empty type wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - When Type is NoAuthorization, IdToken is empty. Section 3.43:
//     "IdToken field SHALL be left empty." The error wraps ErrInvalidValue.
//
// The JSON schema of IdTokenType gives additionalInfo at least one item
// (minItems 1). An empty AdditionalInfo list means the field is absent, so
// NewIdTokenType accepts it and stores no list.
func NewIdTokenType(fields IdTokenTypeFields) (IdTokenType, error) {
	idToken := IdTokenType{
		idToken:        fields.IdToken,
		typ:            fields.Type,
		additionalInfo: cloneList(fields.AdditionalInfo),
		customData:     copyPointer(fields.CustomData),
	}

	err := idToken.validate()
	if err != nil {
		return IdTokenType{}, err
	}

	return idToken, nil
}

// IdToken returns idToken (section 2.28).
func (i IdTokenType) IdToken() IdentifierString36 {
	return i.idToken
}

// Type returns type (section 2.28).
func (i IdTokenType) Type() IdTokenEnumType {
	return i.typ
}

// AdditionalInfo returns a copy of additionalInfo (section 2.28), or nil if
// the field is absent. A change to the returned slice does not change the
// [IdTokenType].
func (i IdTokenType) AdditionalInfo() []AdditionalInfoType {
	return slices.Clone(i.additionalInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (i IdTokenType) CustomData() *CustomDataType {
	return copyPointer(i.customData)
}

// String returns a text form of the [IdTokenType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a
// list only by its length. For example:
//
//	IdTokenType{idToken: 04A1B2C3, type: ISO14443, additionalInfo: [1 item]}
//
// The format may change between releases; do not parse it.
func (i IdTokenType) String() string {
	text := newClassText("IdTokenType")
	text.add("idToken", i.idToken.String())
	text.add("type", i.typ.String())
	text.list("additionalInfo", len(i.additionalInfo))
	addOptional(text, "customData", i.customData)

	return text.String()
}

// validate reports whether the [IdTokenType] meets the rules of sections
// 2.28 and 3.43. It returns nil for every value from [NewIdTokenType]. For
// the zero value IdTokenType{}, it returns the *ValidationError of type,
// which wraps [ErrEmptyValue]. A constructor that takes an IdTokenType
// calls validate to reject the zero value. validate never panics.
func (i IdTokenType) validate() error {
	errs := []error{requiredEnum(
		"type",
		idTokenEnumType,
		i.typ,
		idTokenTypeRule,
		idTokenSection,
		idTokenEnumSection,
	)}

	if i.typ == IdTokenEnumTypeNoAuthorization && i.idToken.Value() != "" {
		errs = append(errs, invalidValue(
			"idToken",
			"identifierString[0..36]",
			i.idToken.Value(),
			noAuthorizationRule,
			idTokenEnumSection,
		))
	}

	return errors.Join(errs...)
}
