//go:build !functional && !integration && !(386 || arm || mips || mipsle)

package ocpp201types

import (
	"math"
	"strconv"
	"testing"
)

// An int outside the signed 32-bit range exists only where int has 64
// bits, so this file does not build for the 32-bit GOARCH values.
const (
	testIntOverflow  = math.MaxInt32 + 1
	testIntUnderflow = math.MinInt32 - 1
)

func TestNewInteger_OutOfRange(t *testing.T) {
	t.Parallel()

	inputs := map[string]int{
		"overflow":  testIntOverflow,
		"underflow": testIntUnderflow,
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			intVal, err := NewInteger(input)

			requireValidationError(t, err, ValidationError{
				Field:   "",
				Type:    integerType,
				Value:   strconv.Itoa(input),
				Rule:    integerRule,
				Section: primitiveSection,
				Err:     ErrInvalidValue,
			})

			if intVal != (Integer{}) {
				t.Errorf("expected zero Integer on error, got %v", intVal)
			}
		})
	}
}
