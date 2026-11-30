package ocpp201types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdentifierString20)(nil)

// identifierString20Max is the maximum length of an IdentifierString20, in
// characters.
const identifierString20Max = 20

// IdentifierString20 is the OCPP 2.0.1 primitive datatype
// identifierString[0..20]: an identifier of at most 20 characters. Table 1
// says of identifierString: "This is a case-insensitive dataType and can only
// contain characters from the following character set: a-z, A-Z, 0-9, '*',
// '-', '_', '=', ':', '+', '|', '@', '.'" The length starts at 0, so an empty
// value is valid.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as identifierString[0..20].
type IdentifierString20 struct {
	value string
}

// NewIdentifierString20 creates an [IdentifierString20] from value. The value
// can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 20 characters (identifierString[0..20], section 2.1.4).
//   - Only characters of the identifierString character set: a-z, A-Z, 0-9,
//     '*', '-', '_', '=', ':', '+', '|', '@', '.' (section 2.1.4).
func NewIdentifierString20(value string) (IdentifierString20, error) {
	checked, err := newIdentifierString(
		value,
		identifierString20Max,
		"identifierString[0..20]",
	)

	return IdentifierString20{value: checked}, err
}

// Value returns the string value of the [IdentifierString20], with its case
// as received.
func (s IdentifierString20) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value
// with its case as received.
func (s IdentifierString20) String() string {
	return s.value
}

// Equal reports whether s and other are the same [IdentifierString20],
// ignoring case. Section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "abc" and "ABC" are equal. The == operator compares
// case-sensitively; use Equal to compare as the spec does. A map key compares
// the same way as ==, so for a key that ignores case use
// strings.ToLower(s.String()).
func (s IdentifierString20) Equal(other IdentifierString20) bool {
	return strings.EqualFold(s.value, other.value)
}
