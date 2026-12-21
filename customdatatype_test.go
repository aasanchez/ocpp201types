//go:build !functional && !integration

package ocpp201types

import (
	"encoding/json"
	"testing"
)

const (
	// testVendorId is a vendorId in the reversed DNS form that the OCA
	// advises.
	testVendorId = "com.example"
	// testPropertyName is the name of a custom property.
	testPropertyName = "mode"
	// testPropertyJSON is the JSON text of a custom property.
	testPropertyJSON = `"eco"`
	// methodProperties names the Properties method in a test failure.
	methodProperties = "Properties()"
)

// testCustomData returns a CustomDataType with one property.
func testCustomData(t *testing.T) CustomDataType {
	t.Helper()

	return NewCustomDataType(CustomDataTypeFields{
		VendorId: must[String255](t)(NewString255(testVendorId)),
		Properties: map[string]json.RawMessage{
			testPropertyName: json.RawMessage(testPropertyJSON),
		},
	})
}

func TestNewCustomDataType(t *testing.T) {
	t.Parallel()

	custom := testCustomData(t)

	if got := custom.VendorId().Value(); got != testVendorId {
		t.Errorf(ErrorMethodMismatch, "VendorId()", got, testVendorId)
	}

	if got := string(custom.Properties()[testPropertyName]); got !=
		testPropertyJSON {
		t.Errorf(ErrorMethodMismatch, methodProperties, got, testPropertyJSON)
	}

	want := "CustomDataType{vendorId: com.example, properties: [1 item]}"
	if got := custom.String(); got != want {
		t.Errorf(ErrorMethodMismatch, methodString, got, want)
	}
}

func TestNewCustomDataType_CopiesProperties(t *testing.T) {
	t.Parallel()

	value := json.RawMessage(testPropertyJSON)
	properties := map[string]json.RawMessage{testPropertyName: value}

	custom := NewCustomDataType(CustomDataTypeFields{
		VendorId:   String255{},
		Properties: properties,
	})

	value[firstIndex] = 'X'
	properties["other"] = json.RawMessage("1")

	returned := custom.Properties()
	returned[testPropertyName][firstIndex] = 'Y'
	delete(returned, testPropertyName)

	got := custom.Properties()
	if len(got) != oneItem || string(got[testPropertyName]) !=
		testPropertyJSON {
		t.Errorf(ErrorMethodMismatch, methodProperties, got, testPropertyJSON)
	}
}

func TestNewCustomDataType_NoProperties(t *testing.T) {
	t.Parallel()

	for _, properties := range []map[string]json.RawMessage{
		nil, {},
	} {
		custom := NewCustomDataType(CustomDataTypeFields{
			VendorId:   String255{},
			Properties: properties,
		})

		if got := custom.Properties(); got != nil {
			t.Errorf(ErrorMethodMismatch, methodProperties, got, nil)
		}

		if got := custom.String(); got != "CustomDataType{vendorId: }" {
			t.Errorf(ErrorMethodMismatch, methodString, got, "no properties")
		}
	}
}
