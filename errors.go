package ocpp201types

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrEmptyValue is the sentinel error for an empty value where the
	// spec does not allow an empty value, for example an empty dateTime or
	// an empty decimal. Every constructor follows this rule: an empty input
	// that is not allowed wraps ErrEmptyValue, never [ErrInvalidValue]. A
	// string[0..n] or an identifierString[0..n] can be empty, because its
	// length starts at 0, so NewString20("") returns no error. Use
	// [errors.Is] to check for it.
	ErrEmptyValue = errors.New("value cannot be empty")

	// ErrInvalidValue is the sentinel error for a value that is not empty
	// and breaks a rule of the OCPP 2.0.1 spec, for example a string that
	// is too long or an identifierString with a character outside its
	// character set (Part 2, section 2.1.4 Primitive Datatypes). It is also
	// the sentinel error for a package limit: a value that the spec allows
	// but that the package cannot hold or convert. There are three: a leap
	// second and a year outside 0000 to 9999 in UTC in [NewDateTime], and a
	// value that [Decimal.Float64] cannot convert. For a package limit,
	// [ValidationError] Section is empty and Rule starts with
	// "package limit: ". The godoc of each constructor lists the rules it
	// checks and the spec section of each rule. Use [errors.Is] to check
	// for it.
	ErrInvalidValue = errors.New("invalid value")
)

// specName is the name of the part of the specification that
// [ValidationError] cites.
const specName = "OCPP 2.0.1 Part 2 "

// ValidationError describes one value that breaks a rule of the OCPP 2.0.1
// specification, or a package limit (see [ErrInvalidValue]). Every
// constructor in this package returns its validation failures as
// *ValidationError values.
//
// A *ValidationError wraps [ErrInvalidValue] or [ErrEmptyValue], so
// [errors.Is] still works. Use [errors.AsType] (or [errors.As]) to read the
// field, the OCPP type, the rejected value, the rule and the spec section:
//
//	if validationErr, ok := errors.AsType[*ValidationError](err); ok {
//		fmt.Println(validationErr.Field, validationErr.Section)
//	}
//
// A constructor that checks many rules, such as [NewString20], can return
// one error that joins several *ValidationError values. errors.AsType
// returns the first one. [ValidationErrors] returns all of them.
//
// ValidationError is not an OCPP 2.0.1 type: the spec defines no error
// type. Its Section field holds the section of the rule that failed.
type ValidationError struct {
	// Field is the path to the field, in the spec spelling, from the type
	// that the constructor builds. For example,
	// "chargingSchedule[0].chargingSchedulePeriod[0].limit". Field is empty
	// when the constructor builds one value and not a class, for example
	// [NewInteger] or [NewString20].
	Field string
	// Type is the OCPP type of the field, as the spec writes it. For
	// example "string[0..20]", "identifierString[0..36]", "integer",
	// "decimal" or "dateTime".
	Type string
	// Value is the rejected value as text, exactly as received and with no
	// length limit. It is empty when the value is missing.
	//
	// Error does not include Value. The value can be an idToken or a very
	// long input, and many apps log err.Error(). Read Value only where your
	// app has decided that it is safe to show or log it.
	Value string
	// Rule is the rule that the value breaks. Where the spec states the
	// rule, Rule is the exact spec text, with its capital letters and final
	// period: a sentence of the spec, or the type as a spec table writes
	// it, such as "string[0..20]". Where the package adds a note, the note
	// follows the spec text in square brackets. For a package limit, Rule
	// starts with "package limit: " and names the limit. For the decimal
	// notation, which no section defines, Rule starts with
	// "decimal notation: ". Error prints a shorter form (see
	// [ValidationError.Error]).
	Rule string
	// Section is the section of OCPP 2.0.1 Edition 4, Part 2, that states
	// the rule. Part 2 numbers its sections again in each of its parts, so
	// Section starts with the name of the part: "Generic 2.1.4" (Primitive
	// Datatypes), "Generic 3.1" (Time Format Requirements), "Datatypes 2.N"
	// or "Enumerations 3.N". Section is empty when no section states the
	// rule: a package limit, such as a leap second, which time.Time cannot
	// hold, or the decimal notation of [NewDecimal].
	//
	// To find a package limit, check the Rule prefix, not an empty Section.
	Section string
	// Err is [ErrInvalidValue] or [ErrEmptyValue].
	Err error
}

// Error returns the error in the form
// "field: invalid value (N bytes): rule (Type, OCPP 2.0.1 Part 2 Section)".
// It leaves out the parts that are empty.
//
// The rule follows the Go convention for error strings: Error drops a
// leading "Required. " or "Optional. " and a final period from Rule (also
// the period of the spec text before a note in square brackets), and
// writes its first letter in lower case. For example, the Rule "The number
// of decimal places SHALL NOT exceed the maximum of 3." prints as "the
// number of decimal places SHALL NOT exceed the maximum of 3". Rule keeps
// the exact spec text.
//
// Error never includes the rejected value, only its length in bytes. The
// value can be an idToken or an input of any size, and it must not reach
// the logs of the app by default. The app decides whether to show the
// value: it can read the Value field.
func (e *ValidationError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	if e.Err != nil {
		text.WriteString(e.Err.Error())
	}

	if !errors.Is(e.Err, ErrEmptyValue) {
		text.WriteString(" (")
		text.WriteString(byteCount(len(e.Value)))
		text.WriteString(")")
	}

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if source := errorSource(e.Type, e.Section); source != "" {
		text.WriteString(" (" + source + ")")
	}

	return text.String()
}

// errorSource returns the type and the spec section that Error prints at
// the end, for example "string[0..20], OCPP 2.0.1 Part 2 Generic 2.1.4".
// It returns "" when both are empty.
func errorSource(typeName, section string) string {
	switch {
	case section == "":
		return typeName
	case typeName == "":
		return specName + section
	default:
		return typeName + ", " + specName + section
	}
}

// errorRule returns rule in the form of a Go error string, for Error. It
// drops a leading "Required. " or "Optional. " (the cardinality, which the
// error already states), drops a final period and the period of the spec
// text before a package note in square brackets, and writes the first letter
// in lower case, unless the first word is an acronym or a keyword in
// capitals such as "RFC" or "SHALL". Rule keeps the exact spec text.
func errorRule(rule string) string {
	for _, prefix := range []string{"Required. ", "Optional. "} {
		rule = strings.TrimPrefix(rule, prefix)
	}

	rule = strings.TrimSuffix(rule, ".")
	rule = strings.ReplaceAll(rule, ". [", " [")

	word, _, _ := strings.Cut(rule, " ")
	if word == "" || isCapitalWord(word) {
		return rule
	}

	return lowerFirstByte(rule)
}

// lowerFirstByte returns text with its first byte in lower case. text is
// not empty.
func lowerFirstByte(text string) string {
	const firstLength = 1

	return strings.ToLower(text[:firstLength]) + text[firstLength:]
}

// isCapitalWord reports whether word has two or more letters and its second
// byte is an upper case ASCII letter, as in "RFC", "ISO" or "SHALL".
func isCapitalWord(word string) bool {
	const (
		minLength    = 2
		secondLetter = 1
	)

	return len(word) >= minLength &&
		word[secondLetter] >= 'A' && word[secondLetter] <= 'Z'
}

// byteCount returns n as "1 byte" or "N bytes".
func byteCount(n int) string {
	return countOf(n, "byte")
}

// itemCount returns n as "1 item" or "N items", for the String method of a
// class with a list.
func itemCount(n int) string {
	return countOf(n, "item")
}

// countOf returns n followed by noun, with an "s" unless n is 1.
func countOf(count int, noun string) string {
	const singular = 1

	if count != singular {
		noun += "s"
	}

	return strconv.Itoa(count) + " " + noun
}

// Unwrap returns Err, so that errors.Is(err, [ErrInvalidValue]) and
// errors.Is(err, [ErrEmptyValue]) work.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// ValidationErrors returns every [*ValidationError] in err, in order. It
// looks through errors joined with [errors.Join] and errors wrapped with
// fmt.Errorf. It returns nil if err holds no *ValidationError. It skips a
// nil *ValidationError, so every element of the result is non-nil.
func ValidationErrors(err error) []*ValidationError {
	var found []*ValidationError

	walkValidationErrors(err, func(validationErr *ValidationError) {
		found = append(found, validationErr)
	})

	return found
}

// walkValidationErrors calls visit for every [*ValidationError] in the tree
// of err. It does not look inside a *ValidationError.
func walkValidationErrors(err error, visit func(*ValidationError)) {
	if err == nil {
		return
	}

	//nolint:errorlint // The type switch walks the tree one level at a time.
	switch wrapped := err.(type) {
	case *ValidationError:
		// A typed nil *ValidationError in an error interface is not nil,
		// so the check above does not catch it. It holds no error.
		if wrapped != nil {
			visit(wrapped)
		}
	case interface{ Unwrap() []error }:
		walkEachValidationError(wrapped.Unwrap(), visit)
	case interface{ Unwrap() error }:
		walkValidationErrors(wrapped.Unwrap(), visit)
	default:
		// Any other error holds no *ValidationError.
	}
}

// walkEachValidationError calls walkValidationErrors for each error of
// errs, in order.
func walkEachValidationError(errs []error, visit func(*ValidationError)) {
	for _, inner := range errs {
		walkValidationErrors(inner, visit)
	}
}

// inField adds field to the front of the Field path of every
// [*ValidationError] in err, and returns err. A constructor uses it when a
// field of its class fails, so that the error names the full path, for
// example "groupIdToken.idToken" or "additionalInfo[0].type". It returns nil
// if err is nil.
func inField(field string, err error) error {
	walkValidationErrors(err, func(validationErr *ValidationError) {
		switch {
		case validationErr.Field == "":
			validationErr.Field = field
		case strings.HasPrefix(validationErr.Field, "["):
			validationErr.Field = field + validationErr.Field
		default:
			validationErr.Field = field + "." + validationErr.Field
		}
	})

	return err
}

// invalidValue returns a [*ValidationError] that wraps [ErrInvalidValue].
// field is empty for a primitive; a class passes the name of its field.
func invalidValue(
	field, ocppType, value, rule, section string,
) *ValidationError {
	return &ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     ErrInvalidValue,
	}
}

// emptyValue returns a [*ValidationError] that wraps [ErrEmptyValue].
func emptyValue(field, ocppType, rule, section string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   "",
		Rule:    rule,
		Section: section,
		Err:     ErrEmptyValue,
	}
}

// emptyEnum returns a [*ValidationError] that wraps [ErrEmptyValue] for an
// empty value of the enumeration ocppType, defined in the given spec
// section. The empty string is not a value of any enumeration.
func emptyEnum(field, ocppType, section string) *ValidationError {
	return emptyValue(
		field,
		ocppType,
		"the empty string is not a value of the "+ocppType+" enumeration",
		section,
	)
}

// enumRule returns the rule that a value of the enumeration ocppType
// breaks when it is not one of the values of ocppType.
func enumRule(ocppType string) string {
	return "not a value of the " + ocppType + " enumeration"
}

// invalidEnum returns a [*ValidationError] for a value that is not one of the
// values of the enumeration ocppType, defined in the given spec section.
func invalidEnum(field, ocppType, value, section string) *ValidationError {
	return invalidValue(field, ocppType, value, enumRule(ocppType), section)
}

// validator is a class with a rule that its zero value can break. Its
// validate method returns nil for every value from its constructor.
type validator interface {
	validate() error
}

// optionalClass checks an optional class field of a class. It returns nil
// when the field is absent (value is nil). Otherwise it returns the errors
// of the validate method of the field, with field added to the front of
// each Field path (see inField).
func optionalClass[T validator](field string, value *T) error {
	if value == nil {
		return nil
	}

	return inField(field, (*value).validate())
}

// classItems checks each item of a list field of a class. It returns the
// errors of the validate method of each item, with "field[i]" added to the
// front of each Field path (see inField), joined in order.
func classItems[T validator](field string, list []T) error {
	errs := make([]error, noLength, len(list))

	for index, item := range list {
		itemField := field + "[" + strconv.Itoa(index) + "]"
		errs = append(errs, inField(itemField, item.validate()))
	}

	return errors.Join(errs...)
}

// maxItems checks that a list field of a class has at most limit items. It
// returns a [*ValidationError] that wraps [ErrInvalidValue] when count is
// larger, with the count of items as Value, for example "5 items".
func maxItems(
	field, ocppType, rule, section string,
	count, limit int,
) error {
	if count <= limit {
		return nil
	}

	return invalidValue(field, ocppType, itemCount(count), rule, section)
}

// integerRange checks an optional integer field whose spec gives it a
// range, from low to high. It returns nil when the field is absent (value
// is nil) or holds a value in the range. Otherwise it returns a
// [*ValidationError] that wraps [ErrInvalidValue]. ocppType is the field
// type as the spec writes it, for example "integer, 0 <= val <= 100".
func integerRange(
	field, ocppType, rule, section string,
	value *Integer,
	low, high int32,
) error {
	if value == nil {
		return nil
	}

	number := value.Value()
	if number >= low && number <= high {
		return nil
	}

	return invalidValue(field, ocppType, value.String(), rule, section)
}

// itemRange checks that a required list field of a class has 1 to limit
// items. It returns a [*ValidationError] that wraps [ErrEmptyValue] when
// the list is empty, and the error of maxItems when it has more than limit
// items.
func itemRange(
	field, ocppType, rule, section string,
	count, limit int,
) error {
	if count == noLength {
		return emptyValue(field, ocppType, rule, section)
	}

	return maxItems(field, ocppType, rule, section, count, limit)
}
