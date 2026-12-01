package ocpp201types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdentifierString6)(nil)

// identifierString6Max is the maximum length of an IdentifierString6, in
// characters.
const identifierString6Max = 6

// IdentifierString6 is the OCPP 2.0.1 primitive datatype
// identifierString[0..6]: an identifier of at most 6 characters. Table 1 says
// of identifierString: "This is a case-insensitive dataType and can only
// contain characters from the following character set: a-z, A-Z, 0-9, '*',
// '-', '_', '=', ':', '+', '|', '@', '.'" The length starts at 0, so an empty
// value is valid.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as identifierString[0..6].
type IdentifierString6 struct {
	value string
}

// NewIdentifierString6 creates an [IdentifierString6] from value. The value
// can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 6 characters (identifierString[0..6], section 2.1.4).
//   - Only characters of the identifierString character set: a-z, A-Z, 0-9,
//     '*', '-', '_', '=', ':', '+', '|', '@', '.' (section 2.1.4).
func NewIdentifierString6(value string) (IdentifierString6, error) {
	checked, err := newIdentifierString(
		value,
		identifierString6Max,
		"identifierString[0..6]",
	)

	return IdentifierString6{value: checked}, err
}

// Value returns the string value of the [IdentifierString6], with its case as
// received.
func (s IdentifierString6) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value
// with its case as received.
func (s IdentifierString6) String() string {
	return s.value
}

// Equal reports whether s and other are the same [IdentifierString6],
// ignoring case. Section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "abc" and "ABC" are equal. The == operator compares
// case-sensitively; use Equal to compare as the spec does. A map key compares
// the same way as ==, so for a key that ignores case use
// strings.ToLower(s.String()).
func (s IdentifierString6) Equal(other IdentifierString6) bool {
	return strings.EqualFold(s.value, other.value)
}
