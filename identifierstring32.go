package ocpp201types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdentifierString32)(nil)

// identifierString32Max is the maximum length of an IdentifierString32, in
// characters.
const identifierString32Max = 32

// IdentifierString32 is the OCPP 2.0.1 primitive datatype
// identifierString[0..32]: an identifier of at most 32 characters. Table 1
// says of identifierString: "This is a case-insensitive dataType and can only
// contain characters from the following character set: a-z, A-Z, 0-9, '*',
// '-', '_', '=', ':', '+', '|', '@', '.'" The length starts at 0, so an empty
// value is valid.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as identifierString[0..32].
type IdentifierString32 struct {
	value string
}

// NewIdentifierString32 creates an [IdentifierString32] from value. The value
// can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 32 characters (identifierString[0..32], section 2.1.4).
//   - Only characters of the identifierString character set: a-z, A-Z, 0-9,
//     '*', '-', '_', '=', ':', '+', '|', '@', '.' (section 2.1.4).
func NewIdentifierString32(value string) (IdentifierString32, error) {
	checked, err := newIdentifierString(
		value,
		identifierString32Max,
		"identifierString[0..32]",
	)

	return IdentifierString32{value: checked}, err
}

// Value returns the string value of the [IdentifierString32], with its case
// as received.
func (s IdentifierString32) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value
// with its case as received.
func (s IdentifierString32) String() string {
	return s.value
}

// Equal reports whether s and other are the same [IdentifierString32],
// ignoring case. Section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "abc" and "ABC" are equal. The == operator compares
// case-sensitively; use Equal to compare as the spec does. A map key compares
// the same way as ==, so for a key that ignores case use
// strings.ToLower(s.String()).
func (s IdentifierString32) Equal(other IdentifierString32) bool {
	return strings.EqualFold(s.value, other.value)
}
