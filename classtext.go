package ocpp201types

import (
	"fmt"
	"strings"
)

// noLength is the length of an empty list or map.
const noLength = 0

// classText builds the debugging text that the String method of a class
// returns: the type name, then each field that is set, in the order of the
// spec table, under its spec field name, for example
// "EVSEType{id: 1, connectorId: 2}".
type classText struct {
	text      strings.Builder
	separator string
}

// newClassText starts the text of a value of the class typeName.
func newClassText(typeName string) *classText {
	text := &classText{text: strings.Builder{}, separator: ""}
	text.text.WriteString(typeName + "{")

	return text
}

// String ends the text and returns it.
func (c *classText) String() string {
	return c.text.String() + "}"
}

// add writes the field with its value.
func (c *classText) add(field, value string) {
	c.text.WriteString(c.separator + field + ": " + value)
	c.separator = ", "
}

// list writes a list field by its length, for example
// "evseId: [2 items]". It writes nothing for an absent list.
func (c *classText) list(field string, length int) {
	if length > noLength {
		c.add(field, "["+itemCount(length)+"]")
	}
}

// addOptional writes the field when value is not nil.
func addOptional[T fmt.Stringer](text *classText, field string, value *T) {
	if value != nil {
		text.add(field, (*value).String())
	}
}
