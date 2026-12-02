package ocpp201types

import (
	"errors"
	"strconv"
)

// enumeration is the set of OCPP 2.0.1 enumeration types in this package.
// Each one is a string type with an IsValid method that reports whether the
// value is one of the spellings in its section of Part 2, Enumerations.
type enumeration interface {
	~string
	IsValid() bool
}

// parseEnum converts input to the enumeration type T. It accepts input only
// if it is exactly one of the values of T: the match is case-sensitive and
// input is not trimmed. typeName and section name the type and its section,
// for example "IdTokenEnumType" and "Enumerations 3.43". It returns a
// [*ValidationError] that wraps [ErrEmptyValue] if input is empty, and one
// that wraps [ErrInvalidValue] if input is any other text that is not a
// value of T.
//
//nolint:ireturn // T is a concrete enumeration type, not an interface.
func parseEnum[T enumeration](input, typeName, section string) (T, error) {
	if input == "" {
		return "", emptyEnum("", typeName, section)
	}

	value := T(input)
	if !value.IsValid() {
		return "", invalidEnum("", typeName, input, section)
	}

	return value, nil
}

// requiredEnum checks a required enumeration field of a class. It returns a
// [*ValidationError] that wraps [ErrEmptyValue] when the field is empty, as
// in the zero value of the class, and one that wraps [ErrInvalidValue] when
// the field holds a string that is not a value of the enumeration. It
// returns nil when the field holds a value of the enumeration.
//
// rule and section are those of the class field, for example the
// description of status and "Datatypes 2.27" for [IdTokenInfoType].
// enumSection is the section of the enumeration, for example
// "Enumerations 3.3" for [AuthorizationStatusEnumType].
func requiredEnum[E enumeration](
	field, ocppType string,
	value E,
	rule, section, enumSection string,
) error {
	if value == "" {
		return emptyValue(field, ocppType, rule, section)
	}

	if !value.IsValid() {
		return invalidEnum(field, ocppType, string(value), enumSection)
	}

	return nil
}

// optionalEnum checks an optional enumeration field of a class. It returns
// nil when the field is absent (value is nil) or holds a value of the
// enumeration. It returns a [*ValidationError] that wraps [ErrEmptyValue]
// when the field holds the empty string, and one that wraps
// [ErrInvalidValue] when it holds any other string that is not a value of
// the enumeration. enumSection is the section of the enumeration.
func optionalEnum[E enumeration](
	field, ocppType string,
	value *E,
	enumSection string,
) error {
	switch {
	case value == nil || (*value).IsValid():
		return nil
	case *value == "":
		return emptyEnum(field, ocppType, enumSection)
	default:
		return invalidEnum(field, ocppType, string(*value), enumSection)
	}
}

// enumItems checks each item of a list field of enumeration values. It
// returns, joined in order, the error of optionalEnum for each item that
// is not a value of the enumeration, with "field[i]" as its Field.
func enumItems[E enumeration](
	field, ocppType string,
	list []E,
	enumSection string,
) error {
	errs := make([]error, noLength, len(list))

	for index, item := range list {
		itemField := field + "[" + strconv.Itoa(index) + "]"
		errs = append(
			errs,
			optionalEnum(itemField, ocppType, &item, enumSection),
		)
	}

	return errors.Join(errs...)
}
