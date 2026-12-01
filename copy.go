package ocpp201types

import "slices"

// copyPointer returns a pointer to a copy of *value, or nil when value is
// nil. Constructors use it so that a class never shares memory with the
// fields the caller passed in.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}

// cloneList returns a copy of list, or nil when list is empty. A class
// stores an optional list (cardinality 0..*) this way, so that an empty
// list and an absent list are the same value.
func cloneList[T any](list []T) []T {
	if len(list) == noLength {
		return nil
	}

	return slices.Clone(list)
}
