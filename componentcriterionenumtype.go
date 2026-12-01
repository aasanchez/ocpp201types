package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ComponentCriterionEnumType("")

// ComponentCriterionEnumType is the OCPP 2.0.1 enumeration
// ComponentCriterionEnumType.
//
// Part 2 says that ComponentCriterionEnumType is used by:
// getReport:GetReportRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.21
// ComponentCriterionEnumType.
type ComponentCriterionEnumType string

// [ComponentCriterionEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.21.
const (
	// ComponentCriterionEnumTypeActive is "Active": "Components that are
	// active, i.e. having Active = 1"
	ComponentCriterionEnumTypeActive ComponentCriterionEnumType = "Active"
	// ComponentCriterionEnumTypeAvailable is "Available": "Components that
	// are available, i.e. having Available = 1"
	ComponentCriterionEnumTypeAvailable ComponentCriterionEnumType = "Available"
	// ComponentCriterionEnumTypeEnabled is "Enabled": "Components that are
	// enabled, i.e. having Enabled = 1"
	ComponentCriterionEnumTypeEnabled ComponentCriterionEnumType = "Enabled"
	// ComponentCriterionEnumTypeProblem is "Problem": "Components that
	// reported a problem, i.e. having Problem = 1"
	ComponentCriterionEnumTypeProblem ComponentCriterionEnumType = "Problem"
)

// IsValid reports whether the value is one of the
// [ComponentCriterionEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.21.
func (c ComponentCriterionEnumType) IsValid() bool {
	switch c {
	case ComponentCriterionEnumTypeActive,
		ComponentCriterionEnumTypeAvailable,
		ComponentCriterionEnumTypeEnabled,
		ComponentCriterionEnumTypeProblem:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ComponentCriterionEnumType) String() string {
	return string(c)
}

// ParseComponentCriterionEnumType returns the [ComponentCriterionEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.21. The match is case-sensitive and input is not
// trimmed. For example, ParseComponentCriterionEnumType("Active") returns
// ComponentCriterionEnumTypeActive, but
// ParseComponentCriterionEnumType("active") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ComponentCriterionEnumType values of section 3.21.
func ParseComponentCriterionEnumType(
	input string,
) (ComponentCriterionEnumType, error) {
	return parseEnum[ComponentCriterionEnumType](
		input,
		"ComponentCriterionEnumType",
		"Enumerations 3.21",
	)
}
