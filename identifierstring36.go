package ocpp201types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdentifierString36)(nil)

// identifierString36Max is the maximum length of an IdentifierString36, in
// characters.
const identifierString36Max = 36

// IdentifierString36 is the OCPP 2.0.1 primitive datatype
// identifierString[0..36]: an identifier of at most 36 characters. Table 1
// says of identifierString: "This is a case-insensitive dataType and can only
// contain characters from the following character set: a-z, A-Z, 0-9, '*',
// '-', '_', '=', ':', '+', '|', '@', '.'" The length starts at 0, so an empty
// value is valid.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as identifierString[0..36].
type IdentifierString36 struct {
	value string
}

// NewIdentifierString36 creates an [IdentifierString36] from value. The value
// can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 36 characters (identifierString[0..36], section 2.1.4).
//   - Only characters of the identifierString character set: a-z, A-Z, 0-9,
//     '*', '-', '_', '=', ':', '+', '|', '@', '.' (section 2.1.4).
func NewIdentifierString36(value string) (IdentifierString36, error) {
	checked, err := newIdentifierString(
		value,
		identifierString36Max,
		"identifierString[0..36]",
	)

	return IdentifierString36{value: checked}, err
}

// Value returns the string value of the [IdentifierString36], with its case
// as received.
func (s IdentifierString36) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value
// with its case as received.
func (s IdentifierString36) String() string {
	return s.value
}

// Equal reports whether s and other are the same [IdentifierString36],
// ignoring case. Section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "abc" and "ABC" are equal. The == operator compares
// case-sensitively; use Equal to compare as the spec does. A map key compares
// the same way as ==, so for a key that ignores case use
// strings.ToLower(s.String()).
func (s IdentifierString36) Equal(other IdentifierString36) bool {
	return strings.EqualFold(s.value, other.value)
}
