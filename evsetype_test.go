//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testZero and testNegative are integers that are not above 0.
	testZero     = 0
	testNegative = -1
)

func TestNewEVSEType(t *testing.T) {
	t.Parallel()

	connector := mustInteger(t, twoItems)

	evse := must[EVSEType](t)(NewEVSEType(EVSETypeFields{
		Id:          mustInteger(t, oneItem),
		ConnectorId: &connector,
		CustomData:  nil,
	}))

	if evse.Id().Value() != oneItem || *evse.ConnectorId() != connector ||
		evse.CustomData() != nil {
		t.Errorf(errAccessorsFmt, evse)
	}

	wantString(t, evse.String(), "EVSEType{id: 1, connectorId: 2}")
}

func TestNewEVSEType_IdNotAboveZero(t *testing.T) {
	t.Parallel()

	for _, evseId := range []int{testZero, testNegative} {
		evse, err := NewEVSEType(EVSETypeFields{
			Id:          mustInteger(t, evseId),
			ConnectorId: nil,
			CustomData:  nil,
		})

		requireValidationError(t, err, ValidationError{
			Field:   "id",
			Type:    integerType,
			Value:   mustInteger(t, evseId).String(),
			Rule:    evseIdRule,
			Section: evseSection,
			Err:     ErrInvalidValue,
		})

		if evse.Id().Value() != testZero {
			t.Errorf("NewEVSEType returned %v on error", evse)
		}
	}
}

func TestNewComponentType(t *testing.T) {
	t.Parallel()

	evse := must[EVSEType](t)(NewEVSEType(EVSETypeFields{
		Id: mustInteger(t, oneItem), ConnectorId: nil, CustomData: nil,
	}))
	instance := must[IdentifierString50](t)(NewIdentifierString50("Left"))

	component := must[ComponentType](t)(NewComponentType(ComponentTypeFields{
		Name: must[IdentifierString50](t)(
			NewIdentifierString50("Connector"),
		),
		Instance:   &instance,
		Evse:       &evse,
		CustomData: nil,
	}))

	if component.Name().Value() != "Connector" ||
		*component.Instance() != instance ||
		component.Evse().Id().Value() != oneItem ||
		component.CustomData() != nil {
		t.Errorf(errAccessorsFmt, component)
	}

	wantString(t, component.String(),
		"ComponentType{name: Connector, instance: Left, evse: "+
			"EVSEType{id: 1}}")
}

func TestNewComponentType_ZeroEVSE(t *testing.T) {
	t.Parallel()

	_, err := NewComponentType(ComponentTypeFields{
		Name:       IdentifierString50{},
		Instance:   nil,
		Evse:       &EVSEType{},
		CustomData: nil,
	})

	requireFieldErrors(t, err, ErrInvalidValue, "evse.id")
}
