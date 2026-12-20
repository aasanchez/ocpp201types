//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewAuthorizationData shows that the error of a nested class names
// the path of the field: the zero value IdTokenType{} has no type.
func ExampleNewAuthorizationData() {
	_, err := types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTokenInfo: nil,
		IdToken:     types.IdTokenType{},
		CustomData:  nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field,
			errors.Is(validationErr, types.ErrEmptyValue))
	}
	// Output:
	// idToken.type true
}
