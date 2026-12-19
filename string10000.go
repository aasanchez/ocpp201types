package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String10000)(nil)

// string10000Max is the maximum length of a String10000, in characters.
const string10000Max = 10000

// String10000 is the OCPP 2.0.1 primitive datatype string[0..10000]: a string
// of at most 10000 characters. Table 1 says of string: "The characters defined
// in the UTF-8 character set are allowed to be used." The length starts at 0,
// so an empty value is valid. A string is case-sensitive: the == operator
// compares two values as the spec does.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..10000].
type String10000 struct {
	value string
}

// NewString10000 creates a [String10000] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 10000 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..10000], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString10000(value string) (String10000, error) {
	checked, err := newString(value, string10000Max, "string[0..10000]")

	return String10000{value: checked}, err
}

// Value returns the string value of the [String10000].
func (s String10000) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String10000) String() string {
	return s.value
}
