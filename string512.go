package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String512)(nil)

// string512Max is the maximum length of a String512, in characters.
const string512Max = 512

// String512 is the OCPP 2.0.1 primitive datatype string[0..512]: a string of
// at most 512 characters. Table 1 says of string: "The characters defined in
// the UTF-8 character set are allowed to be used." The length starts at 0, so
// an empty value is valid. A string is case-sensitive: the == operator
// compares two values as the spec does.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..512].
type String512 struct {
	value string
}

// NewString512 creates a [String512] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 512 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..512], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString512(value string) (String512, error) {
	checked, err := newString(value, string512Max, "string[0..512]")

	return String512{value: checked}, err
}

// Value returns the string value of the [String512].
func (s String512) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String512) String() string {
	return s.value
}
