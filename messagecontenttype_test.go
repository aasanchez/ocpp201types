//go:build !functional && !integration

package ocpp201types

import "testing"

// messageFields returns the fields of a MessageContentType with format and
// content.
func messageFields(
	t *testing.T,
	format MessageFormatEnumType,
	content string,
) MessageContentTypeFields {
	t.Helper()

	return MessageContentTypeFields{
		Format:     format,
		Language:   nil,
		Content:    must[String512](t)(NewString512(content)),
		CustomData: nil,
	}
}

func TestNewMessageContentType(t *testing.T) {
	t.Parallel()

	language := must[String8](t)(NewString8("en"))
	fields := messageFields(t, MessageFormatEnumTypeUTF8, "Welcome")
	fields.Language = &language

	message := must[MessageContentType](t)(NewMessageContentType(fields))

	if message.Format() != MessageFormatEnumTypeUTF8 ||
		*message.Language() != language ||
		message.Content().Value() != "Welcome" ||
		message.CustomData() != nil {
		t.Errorf(errAccessorsFmt, message)
	}

	wantString(t, message.String(),
		"MessageContentType{format: UTF8, language: en, content: Welcome}")
}

func TestNewMessageContentType_Format(t *testing.T) {
	t.Parallel()

	_, err := NewMessageContentType(messageFields(t, "", "x"))
	requireFieldErrors(t, err, ErrEmptyValue, "format")

	_, err = NewMessageContentType(messageFields(t, testUnknownValue, "x"))
	requireValidationError(t, err, ValidationError{
		Field:   "format",
		Type:    messageFormatType,
		Value:   testUnknownValue,
		Rule:    enumRule(messageFormatType),
		Section: messageFormatSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewMessageContentType_ASCII(t *testing.T) {
	t.Parallel()

	for _, content := range []string{"", " Hello, World! ~", "0-9 {}"} {
		_, err := NewMessageContentType(
			messageFields(t, MessageFormatEnumTypeASCII, content),
		)
		if err != nil {
			t.Errorf("content %q: %v", content, err)
		}
	}

	for _, content := range []string{"Año", "line\nbreak", "tab\t", "\x7f"} {
		_, err := NewMessageContentType(
			messageFields(t, MessageFormatEnumTypeASCII, content),
		)
		requireValidationError(t, err, ValidationError{
			Field:   "content",
			Type:    "string[0..512]",
			Value:   content,
			Rule:    asciiContentRule,
			Section: messageFormatSection,
			Err:     ErrInvalidValue,
		})

		_, err = NewMessageContentType(
			messageFields(t, MessageFormatEnumTypeUTF8, content),
		)
		if err != nil {
			t.Errorf("UTF8 content %q: %v", content, err)
		}
	}
}
