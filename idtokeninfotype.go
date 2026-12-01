package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdTokenInfoType)(nil)

//nolint:gosec // Spec names and rules, not credentials.
const (
	// idTokenInfoSection is the section of Part 2 that defines
	// IdTokenInfoType.
	idTokenInfoSection = "Datatypes 2.27"
	// authorizationStatusSection is the section of
	// AuthorizationStatusEnumType.
	authorizationStatusSection = "Enumerations 3.3"
	// authorizationStatusType is the spec name of
	// AuthorizationStatusEnumType.
	authorizationStatusType = "AuthorizationStatusEnumType"
	// idTokenInfoStatusRule is the description of status in section 2.27.
	idTokenInfoStatusRule = "Required. Current status of the ID Token."
	// chargingPriorityRule is the description of chargingPriority in
	// section 2.27. It states the range -9 to 9.
	chargingPriorityRule = "Optional. Priority from a business point of " +
		"view. Default priority is 0, The range is from -9 to 9. Higher " +
		"values indicate a higher priority. The chargingPriority in " +
		"TransactionEventResponse overrules this one."
	// minChargingPriority and maxChargingPriority are the range of
	// chargingPriority (section 2.27).
	minChargingPriority = -9
	maxChargingPriority = 9
	// language2Field and language2Type name the field language2.
	language2Field = "language2"
	language2Type  = "string[0..8]"
	// language2Rule is the description of language2 in section 2.27. It
	// states the two rules on language2.
	language2Rule = "Optional. Second preferred user interface language " +
		"of identifier user. Don’t use when language1 is omitted, has to " +
		"be different from language1. Contains a language code as " +
		"defined in [RFC5646]."
)

// IdTokenInfoTypeFields holds the validated fields of an [IdTokenInfoType]
// (section 2.27). Build each field with its own constructor;
// [NewIdTokenInfoType] checks them. Set an optional field to nil to leave
// it absent.
type IdTokenInfoTypeFields struct {
	// Status is status, [AuthorizationStatusEnumType], 1..1 (section 3.3).
	// Spec: "Required. Current status of the ID Token."
	Status AuthorizationStatusEnumType
	// CacheExpiryDateTime is cacheExpiryDateTime, dateTime, 0..1. Spec:
	// "Optional. Date and Time after which the token must be considered
	// invalid."
	CacheExpiryDateTime *DateTime
	// ChargingPriority is chargingPriority, integer, 0..1. Spec: "Optional.
	// Priority from a business point of view. Default priority is 0, The
	// range is from -9 to 9. Higher values indicate a higher priority. The
	// chargingPriority in TransactionEventResponse overrules this one."
	ChargingPriority *Integer
	// Language1 is language1, string[0..8], 0..1. Spec: "Optional.
	// Preferred user interface language of identifier user. Contains a
	// language code as defined in [RFC5646]."
	Language1 *String8
	// EvseId is evseId, integer, 0..*. Spec: "Optional. Only used when the
	// IdToken is only valid for one or more specific EVSEs, not for the
	// entire Charging Station." An empty list leaves the field absent.
	EvseId []Integer
	// Language2 is language2, string[0..8], 0..1. Spec: "Optional. Second
	// preferred user interface language of identifier user. Don’t use when
	// language1 is omitted, has to be different from language1. Contains a
	// language code as defined in [RFC5646]."
	Language2 *String8
	// GroupIdToken is groupIdToken, [IdTokenType], 0..1 (section 2.28).
	// Spec: "Optional. This contains the group identifier."
	GroupIdToken *IdTokenType
	// PersonalMessage is personalMessage, [MessageContentType], 0..1
	// (section 2.30). Spec: "Optional. Personal message that can be shown
	// to the EV Driver and can be used for tariff information, user
	// greetings etc."
	PersonalMessage *MessageContentType
	// CustomData is customData, [CustomDataType], 0..1.
	CustomData *CustomDataType
}

// IdTokenInfoType is the OCPP 2.0.1 class IdTokenInfoType: "Contains status
// information about an identifier. It is advised to not stop charging for a
// token that expires during charging, as ExpiryDate is only used for
// caching purposes. If ExpiryDate is not given, the status has no end
// date."
//
// Fields: status ([AuthorizationStatusEnumType], 1..1), cacheExpiryDateTime
// (dateTime, 0..1), chargingPriority (integer, 0..1), language1
// (string[0..8], 0..1), evseId (integer, 0..*), language2 (string[0..8],
// 0..1), groupIdToken ([IdTokenType], 0..1), personalMessage
// ([MessageContentType], 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value IdTokenInfoType{} is not valid: it has no status.
//
// IdTokenInfoType holds a list (evseId), so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.27
// IdTokenInfoType.
type IdTokenInfoType struct {
	status              AuthorizationStatusEnumType
	cacheExpiryDateTime *DateTime
	chargingPriority    *Integer
	language1           *String8
	evseId              []Integer
	language2           *String8
	groupIdToken        *IdTokenType
	personalMessage     *MessageContentType
	customData          *CustomDataType
}

// NewIdTokenInfoType creates a new [IdTokenInfoType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue] unless
// the rule says otherwise. The rules of section 2.27:
//   - Status is "Required" and is an [AuthorizationStatusEnumType] value
//     (sections 2.27 and 3.3). An empty status wraps [ErrEmptyValue].
//   - ChargingPriority, when set, is -9 to 9: "The range is from -9 to 9."
//   - Language2 is not set when Language1 is absent: "Don’t use when
//     language1 is omitted".
//   - Language2 is not the same as Language1: it "has to be different from
//     language1". A language code of RFC 5646 is case-insensitive, so "en"
//     and "EN" are the same.
//   - GroupIdToken, when set, meets the rules of [IdTokenType]. The zero
//     value IdTokenType{} does not. The Field of each error starts with
//     "groupIdToken.".
//   - PersonalMessage, when set, meets the rules of [MessageContentType].
//     The zero value MessageContentType{} does not. The Field of each error
//     starts with "personalMessage.".
//
// Not checked: that Language1 and Language2 are RFC 5646 language codes.
// The spec describes the value; it states no rule that a type library can
// check. The JSON schema gives evseId at least one item (minItems 1); an
// empty EvseId list means the field is absent.
func NewIdTokenInfoType(fields IdTokenInfoTypeFields) (IdTokenInfoType, error) {
	info := IdTokenInfoType{
		status:              fields.Status,
		cacheExpiryDateTime: copyPointer(fields.CacheExpiryDateTime),
		chargingPriority:    copyPointer(fields.ChargingPriority),
		language1:           copyPointer(fields.Language1),
		evseId:              cloneList(fields.EvseId),
		language2:           copyPointer(fields.Language2),
		groupIdToken:        copyPointer(fields.GroupIdToken),
		personalMessage:     copyPointer(fields.PersonalMessage),
		customData:          copyPointer(fields.CustomData),
	}

	err := info.validate()
	if err != nil {
		return IdTokenInfoType{}, err
	}

	return info, nil
}

// Status returns status (section 2.27).
func (i IdTokenInfoType) Status() AuthorizationStatusEnumType {
	return i.status
}

// CacheExpiryDateTime returns a copy of cacheExpiryDateTime (section 2.27),
// or nil if the field is absent. If it is absent, "the status has no end
// date".
func (i IdTokenInfoType) CacheExpiryDateTime() *DateTime {
	return copyPointer(i.cacheExpiryDateTime)
}

// ChargingPriority returns a copy of chargingPriority (section 2.27), a
// number from -9 to 9, or nil if the field is absent. Spec: "Default
// priority is 0".
func (i IdTokenInfoType) ChargingPriority() *Integer {
	return copyPointer(i.chargingPriority)
}

// Language1 returns a copy of language1 (section 2.27), or nil if the field
// is absent.
func (i IdTokenInfoType) Language1() *String8 {
	return copyPointer(i.language1)
}

// EvseId returns a copy of evseId (section 2.27), or nil if the field is
// absent. A change to the returned slice does not change the
// [IdTokenInfoType].
func (i IdTokenInfoType) EvseId() []Integer {
	return slices.Clone(i.evseId)
}

// Language2 returns a copy of language2 (section 2.27), or nil if the field
// is absent. When it is set, language1 is set too and differs from it.
func (i IdTokenInfoType) Language2() *String8 {
	return copyPointer(i.language2)
}

// GroupIdToken returns a copy of groupIdToken (section 2.27), or nil if the
// field is absent.
func (i IdTokenInfoType) GroupIdToken() *IdTokenType {
	return copyPointer(i.groupIdToken)
}

// PersonalMessage returns a copy of personalMessage (section 2.27), or nil
// if the field is absent.
func (i IdTokenInfoType) PersonalMessage() *MessageContentType {
	return copyPointer(i.personalMessage)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (i IdTokenInfoType) CustomData() *CustomDataType {
	return copyPointer(i.customData)
}

// String returns a text form of the [IdTokenInfoType] for debugging. It
// lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	IdTokenInfoType{status: Accepted, chargingPriority: 2, evseId: [1 item]}
//
// The format may change between releases; do not parse it.
func (i IdTokenInfoType) String() string {
	text := newClassText("IdTokenInfoType")
	text.add("status", i.status.String())
	addOptional(text, "cacheExpiryDateTime", i.cacheExpiryDateTime)
	addOptional(text, "chargingPriority", i.chargingPriority)
	addOptional(text, "language1", i.language1)
	text.list("evseId", len(i.evseId))
	addOptional(text, "language2", i.language2)
	addOptional(text, "groupIdToken", i.groupIdToken)
	addOptional(text, "personalMessage", i.personalMessage)
	addOptional(text, "customData", i.customData)

	return text.String()
}

// validate reports whether the [IdTokenInfoType] meets the rules of section
// 2.27. It returns nil for every value from [NewIdTokenInfoType]. For the
// zero value IdTokenInfoType{}, it returns the *ValidationError of status,
// which wraps [ErrEmptyValue]. validate never panics.
func (i IdTokenInfoType) validate() error {
	errs := []error{
		requiredEnum(
			"status",
			authorizationStatusType,
			i.status,
			idTokenInfoStatusRule,
			idTokenInfoSection,
			authorizationStatusSection,
		),
		i.checkChargingPriority(),
		i.checkLanguage2(),
	}

	if i.groupIdToken != nil {
		errs = append(errs, inField("groupIdToken", i.groupIdToken.validate()))
	}

	if i.personalMessage != nil {
		errs = append(
			errs,
			inField("personalMessage", i.personalMessage.validate()),
		)
	}

	return errors.Join(errs...)
}

// checkChargingPriority checks that chargingPriority, when set, is -9 to 9
// (section 2.27).
func (i IdTokenInfoType) checkChargingPriority() error {
	if i.chargingPriority == nil {
		return nil
	}

	priority := i.chargingPriority.Value()
	if priority >= minChargingPriority && priority <= maxChargingPriority {
		return nil
	}

	return invalidValue(
		"chargingPriority",
		integerType,
		i.chargingPriority.String(),
		chargingPriorityRule,
		idTokenInfoSection,
	)
}

// checkLanguage2 checks the two rules of section 2.27 on language2: it is
// absent when language1 is absent, and it differs from language1, ignoring
// case as RFC 5646 does.
func (i IdTokenInfoType) checkLanguage2() error {
	switch {
	case i.language2 == nil:
		return nil
	case i.language1 == nil:
		return invalidValue(
			language2Field,
			language2Type,
			i.language2.Value(),
			language2Rule+" [language1 is omitted]",
			idTokenInfoSection,
		)
	case strings.EqualFold(i.language1.Value(), i.language2.Value()):
		return invalidValue(
			language2Field,
			language2Type,
			i.language2.Value(),
			language2Rule+" [language2 is the same as language1]",
			idTokenInfoSection,
		)
	default:
		return nil
	}
}
