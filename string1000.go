package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String1000)(nil)

// string1000Max is the maximum length of a String1000, in characters.
const string1000Max = 1000

// String1000 is the OCPP 2.0.1 primitive datatype string[0..1000]: a string
// of at most 1000 characters. Table 1 says of string: "The characters defined
// in the UTF-8 character set are allowed to be used." The length starts at 0,
// so an empty value is valid. A string is case-sensitive: the == operator
// compares two values as the spec does.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..1000].
type String1000 struct {
	value string
}

// NewString1000 creates a [String1000] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 1000 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..1000], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString1000(value string) (String1000, error) {
	checked, err := newString(value, string1000Max, "string[0..1000]")

	return String1000{value: checked}, err
}

// Value returns the string value of the [String1000].
func (s String1000) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String1000) String() string {
	return s.value
}
