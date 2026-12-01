package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String8)(nil)

// string8Max is the maximum length of a String8, in characters.
const string8Max = 8

// String8 is the OCPP 2.0.1 primitive datatype string[0..8]: a string of at
// most 8 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..8].
type String8 struct {
	value string
}

// NewString8 creates a [String8] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 8 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..8], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString8(value string) (String8, error) {
	checked, err := newString(value, string8Max, "string[0..8]")

	return String8{value: checked}, err
}

// Value returns the string value of the [String8].
func (s String8) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String8) String() string {
	return s.value
}
