//go:build !functional && !integration

package ocpp201types

import "testing"

// fieldStatus is the spec name of the field status.
const fieldStatus = "status"

// infoFields returns the fields of an IdTokenInfoType with status and no
// optional field.
func infoFields(status AuthorizationStatusEnumType) IdTokenInfoTypeFields {
	return IdTokenInfoTypeFields{
		Status:              status,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	}
}

func TestNewIdTokenInfoType(t *testing.T) {
	t.Parallel()

	expiry := must[DateTime](t)(NewDateTime(testTimestamp))
	priority := mustInteger(t, twoItems)
	english := must[String8](t)(NewString8("en"))
	dutch := must[String8](t)(NewString8("nl"))
	group := must[IdTokenType](t)(NewIdTokenType(
		idTokenFields(t, "GROUP1", IdTokenEnumTypeCentral),
	))
	message := must[MessageContentType](t)(NewMessageContentType(
		messageFields(t, MessageFormatEnumTypeUTF8, "Hi"),
	))
	custom := testCustomData(t)

	fields := infoFields(AuthorizationStatusEnumTypeAccepted)
	fields.CacheExpiryDateTime = &expiry
	fields.ChargingPriority = &priority
	fields.Language1 = &english
	fields.EvseId = []Integer{mustInteger(t, oneItem)}
	fields.Language2 = &dutch
	fields.GroupIdToken = &group
	fields.PersonalMessage = &message
	fields.CustomData = &custom

	info := must[IdTokenInfoType](t)(NewIdTokenInfoType(fields))

	if info.Status() != AuthorizationStatusEnumTypeAccepted ||
		*info.CacheExpiryDateTime() != expiry ||
		*info.ChargingPriority() != priority ||
		*info.Language1() != english ||
		len(info.EvseId()) != oneItem ||
		*info.Language2() != dutch ||
		info.GroupIdToken().IdToken().Value() != "GROUP1" ||
		info.PersonalMessage().Content().Value() != "Hi" ||
		info.CustomData().VendorId().Value() != testVendorId {
		t.Errorf(errAccessorsFmt, info)
	}

	wantString(t, info.String(),
		"IdTokenInfoType{status: Accepted, cacheExpiryDateTime: "+
			"2024-01-15T10:30:00Z, chargingPriority: 2, language1: en, "+
			"evseId: [1 item], language2: nl, groupIdToken: "+
			"IdTokenType{idToken: GROUP1, type: Central}, "+
			"personalMessage: MessageContentType{format: UTF8, "+
			"content: Hi}, customData: CustomDataType{vendorId: "+
			"com.example, properties: [1 item]}}")
}

func TestNewIdTokenInfoType_Status(t *testing.T) {
	t.Parallel()

	_, err := NewIdTokenInfoType(infoFields(""))
	requireFieldErrors(t, err, ErrEmptyValue, fieldStatus)

	_, err = NewIdTokenInfoType(infoFields(testUnknownValue))
	requireFieldErrors(t, err, ErrInvalidValue, fieldStatus)
}

func TestNewIdTokenInfoType_ChargingPriority(t *testing.T) {
	t.Parallel()

	for priority, valid := range map[int]bool{
		minChargingPriority - oneItem: false,
		minChargingPriority:           true,
		testZero:                      true,
		maxChargingPriority:           true,
		maxChargingPriority + oneItem: false,
	} {
		fields := infoFields(AuthorizationStatusEnumTypeAccepted)
		fields.ChargingPriority = new(mustInteger(t, priority))

		_, err := NewIdTokenInfoType(fields)
		if valid {
			requireNoError(t, err)

			continue
		}

		requireValidationError(t, err, ValidationError{
			Field:   "chargingPriority",
			Type:    integerType,
			Value:   mustInteger(t, priority).String(),
			Rule:    chargingPriorityRule,
			Section: idTokenInfoSection,
			Err:     ErrInvalidValue,
		})
	}
}

func TestNewIdTokenInfoType_Language2(t *testing.T) {
	t.Parallel()

	english := must[String8](t)(NewString8("en"))
	upper := must[String8](t)(NewString8("EN"))

	fields := infoFields(AuthorizationStatusEnumTypeAccepted)
	fields.Language2 = &english

	_, err := NewIdTokenInfoType(fields)
	requireRules(t, err, []string{language2Rule + " [language1 is omitted]"})

	fields.Language1 = &upper

	_, err = NewIdTokenInfoType(fields)
	requireRules(
		t,
		err,
		[]string{language2Rule + " [language2 is the same as language1]"},
	)
}

func TestNewIdTokenInfoType_NestedClasses(t *testing.T) {
	t.Parallel()

	fields := infoFields("")
	fields.GroupIdToken = &IdTokenType{}
	fields.PersonalMessage = &MessageContentType{}
	fields.EvseId = []Integer{}

	info, err := NewIdTokenInfoType(fields)
	requireFieldErrors(
		t,
		err,
		ErrEmptyValue,
		fieldStatus,
		"groupIdToken.type",
		"personalMessage.format",
	)

	if info.EvseId() != nil {
		t.Errorf("NewIdTokenInfoType returned %v on error", info)
	}
}
