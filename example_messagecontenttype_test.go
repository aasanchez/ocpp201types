//go:build !functional && !integration

package ocpp201types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewMessageContentType_ascii shows the rule of the format ASCII
// (section 3.51): "only printable ASCII allowed".
func ExampleNewMessageContentType_ascii() {
	content, err := types.NewString512("Café")
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, format := range []types.MessageFormatEnumType{
		types.MessageFormatEnumTypeUTF8,
		types.MessageFormatEnumTypeASCII,
	} {
		_, err = types.NewMessageContentType(types.MessageContentTypeFields{
			Format:     format,
			Language:   nil,
			Content:    content,
			CustomData: nil,
		})
		fmt.Println(format, err == nil)
	}
	// Output:
	// UTF8 true
	// ASCII false
}
