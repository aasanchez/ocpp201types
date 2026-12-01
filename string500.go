package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String500)(nil)

// string500Max is the maximum length of a String500, in characters.
const string500Max = 500

// String500 is the OCPP 2.0.1 primitive datatype string[0..500]: a string of
// at most 500 characters. Table 1 says of string: "The characters defined in
// the UTF-8 character set are allowed to be used." The length starts at 0, so
// an empty value is valid. A string is case-sensitive: the == operator
// compares two values as the spec does.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..500].
type String500 struct {
	value string
}

// NewString500 creates a [String500] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 500 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..500], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString500(value string) (String500, error) {
	checked, err := newString(value, string500Max, "string[0..500]")

	return String500{value: checked}, err
}

// Value returns the string value of the [String500].
func (s String500) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String500) String() string {
	return s.value
}
