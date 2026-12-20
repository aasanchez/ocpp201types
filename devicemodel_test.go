//go:build !functional && !integration

package ocpp201types

import "testing"

// testComponent returns the ComponentType named EVSE.
func testComponent(t *testing.T) ComponentType {
	t.Helper()

	return must[ComponentType](t)(NewComponentType(ComponentTypeFields{
		Name:       must[IdentifierString50](t)(NewIdentifierString50("EVSE")),
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	}))
}

// testVariable returns the VariableType named Power.
func testVariable(t *testing.T) VariableType {
	t.Helper()

	return NewVariableType(VariableTypeFields{
		Name:       must[IdentifierString50](t)(NewIdentifierString50("Power")),
		Instance:   nil,
		CustomData: nil,
	})
}

// testComponentVariable is the text form of testComponent and testVariable
// in a String result.
const testComponentVariable = "component: ComponentType{name: EVSE}, " +
	"variable: VariableType{name: Power}"

// attributeTypeField is the spec name of the field attributeType.
const attributeTypeField = "attributeType"

// classEnd ends the text of a class in a String result.
const classEnd = "}"

// testAttributeValue is the value of a variable attribute in the tests.
const testAttributeValue = "32"

// invalidAttribute returns a pointer to an AttributeEnumType value that is
// not in section 3.2.
func invalidAttribute() *AttributeEnumType {
	value := AttributeEnumType(testUnknownValue)

	return &value
}

func TestNewComponentVariableType(t *testing.T) {
	t.Parallel()

	variable := testVariable(t)
	componentVariable := NewComponentVariableType(ComponentVariableTypeFields{
		Component:  testComponent(t),
		Variable:   &variable,
		CustomData: nil,
	})

	if componentVariable.Component().String() != testComponent(t).String() ||
		componentVariable.Variable() == nil ||
		componentVariable.CustomData() != nil {
		t.Errorf(errAccessorsFmt, componentVariable)
	}

	wantString(t, componentVariable.String(),
		"ComponentVariableType{"+testComponentVariable+classEnd)
}

func TestNewGetVariableDataType(t *testing.T) {
	t.Parallel()

	target := AttributeEnumTypeTarget
	data := must[GetVariableDataType](t)(NewGetVariableDataType(
		GetVariableDataTypeFields{
			AttributeType: &target,
			Component:     testComponent(t),
			Variable:      testVariable(t),
			CustomData:    nil,
		},
	))

	if *data.AttributeType() != target ||
		data.Component().String() != testComponent(t).String() ||
		data.Variable().String() != testVariable(t).String() ||
		data.CustomData() != nil {
		t.Errorf(errAccessorsFmt, data)
	}

	wantString(t, data.String(),
		"GetVariableDataType{attributeType: Target, "+
			testComponentVariable+classEnd)

	_, err := NewGetVariableDataType(GetVariableDataTypeFields{
		AttributeType: invalidAttribute(),
		Component:     ComponentType{},
		Variable:      VariableType{},
		CustomData:    nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue, attributeTypeField)
}

func TestNewSetVariableDataType(t *testing.T) {
	t.Parallel()

	value := must[String1000](t)(NewString1000("16"))
	data := must[SetVariableDataType](t)(NewSetVariableDataType(
		SetVariableDataTypeFields{
			AttributeType:  nil,
			AttributeValue: value,
			Component:      testComponent(t),
			Variable:       testVariable(t),
			CustomData:     nil,
		},
	))

	if data.AttributeType() != nil || data.AttributeValue() != value ||
		data.Component().String() != testComponent(t).String() ||
		data.Variable().String() != testVariable(t).String() ||
		data.CustomData() != nil {
		t.Errorf(errAccessorsFmt, data)
	}

	wantString(t, data.String(),
		"SetVariableDataType{attributeValue: 16, "+testComponentVariable+
			classEnd)

	empty := AttributeEnumType("")
	_, err := NewSetVariableDataType(SetVariableDataTypeFields{
		AttributeType:  &empty,
		AttributeValue: String1000{},
		Component:      ComponentType{},
		Variable:       VariableType{},
		CustomData:     nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, attributeTypeField)
}

// getResultFields returns the fields of a GetVariableResultType with
// status and value.
func getResultFields(
	t *testing.T,
	status GetVariableStatusEnumType,
	value *String2500,
) GetVariableResultTypeFields {
	t.Helper()

	return GetVariableResultTypeFields{
		AttributeStatus:     status,
		AttributeType:       nil,
		AttributeValue:      value,
		Component:           testComponent(t),
		Variable:            testVariable(t),
		AttributeStatusInfo: nil,
		CustomData:          nil,
	}
}

func TestNewGetVariableResultType(t *testing.T) {
	t.Parallel()

	value := must[String2500](t)(NewString2500(testAttributeValue))
	actual := AttributeEnumTypeActual
	info := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     must[String20](t)(NewString20("OK")),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	fields := getResultFields(t, GetVariableStatusEnumTypeAccepted, &value)
	fields.AttributeType = &actual
	fields.AttributeStatusInfo = &info

	result := must[GetVariableResultType](t)(NewGetVariableResultType(fields))
	if result.AttributeStatus() != GetVariableStatusEnumTypeAccepted ||
		*result.AttributeType() != actual ||
		*result.AttributeValue() != value ||
		result.Component().String() != testComponent(t).String() ||
		result.Variable().String() != testVariable(t).String() ||
		result.AttributeStatusInfo() == nil || result.CustomData() != nil {
		t.Errorf(errAccessorsFmt, result)
	}

	wantString(t, result.String(),
		"GetVariableResultType{attributeStatus: Accepted, "+
			"attributeType: Actual, attributeValue: 32, "+
			testComponentVariable+
			", attributeStatusInfo: StatusInfoType{reasonCode: OK}}")
}

func TestNewGetVariableResultType_AttributeValue(t *testing.T) {
	t.Parallel()

	_, err := NewGetVariableResultType(
		getResultFields(t, GetVariableStatusEnumTypeRejected, nil),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	empty := String2500{}

	_, err = NewGetVariableResultType(
		getResultFields(t, GetVariableStatusEnumTypeAccepted, &empty),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = NewGetVariableResultType(
		getResultFields(t, GetVariableStatusEnumTypeAccepted, nil),
	)
	requireValidationError(t, err, ValidationError{
		Field:   "attributeValue",
		Type:    "string[0..2500]",
		Value:   "",
		Rule:    attributeValueAcceptedRule,
		Section: "Datatypes 2.26",
		Err:     ErrEmptyValue,
	})
}

func TestNewGetVariableResultType_Enumerations(t *testing.T) {
	t.Parallel()

	fields := getResultFields(t, "", nil)
	_, err := NewGetVariableResultType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, "attributeStatus")

	fields.AttributeStatus = testUnknownValue
	fields.AttributeType = invalidAttribute()
	_, err = NewGetVariableResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"attributeStatus", attributeTypeField)
}

func TestNewSetVariableResultType(t *testing.T) {
	t.Parallel()

	target := AttributeEnumTypeTarget
	info := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     must[String20](t)(NewString20("Reboot")),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	result := must[SetVariableResultType](t)(NewSetVariableResultType(
		SetVariableResultTypeFields{
			AttributeType:       &target,
			AttributeStatus:     SetVariableStatusEnumTypeRebootRequired,
			Component:           testComponent(t),
			Variable:            testVariable(t),
			AttributeStatusInfo: &info,
			CustomData:          nil,
		},
	))

	if *result.AttributeType() != target ||
		result.AttributeStatus() != SetVariableStatusEnumTypeRebootRequired ||
		result.Component().String() != testComponent(t).String() ||
		result.Variable().String() != testVariable(t).String() ||
		result.AttributeStatusInfo() == nil || result.CustomData() != nil {
		t.Errorf(errAccessorsFmt, result)
	}

	wantString(t, result.String(),
		"SetVariableResultType{attributeType: Target, "+
			"attributeStatus: RebootRequired, "+testComponentVariable+
			", attributeStatusInfo: StatusInfoType{reasonCode: Reboot}}")

	_, err := NewSetVariableResultType(SetVariableResultTypeFields{
		AttributeType:       invalidAttribute(),
		AttributeStatus:     "",
		Component:           ComponentType{},
		Variable:            VariableType{},
		AttributeStatusInfo: nil,
		CustomData:          nil,
	})
	if len(ValidationErrors(err)) != twoItems {
		t.Fatalf("errors = %v, want attributeType and attributeStatus", err)
	}
}

// attributeFields returns the fields of a VariableAttributeType with value
// and mutability.
func attributeFields(
	value *String2500,
	mutability *MutabilityEnumType,
) VariableAttributeTypeFields {
	return VariableAttributeTypeFields{
		Type:       nil,
		Value:      value,
		Mutability: mutability,
		Persistent: nil,
		Constant:   nil,
		CustomData: nil,
	}
}

func TestNewVariableAttributeType(t *testing.T) {
	t.Parallel()

	value := must[String2500](t)(NewString2500(testAttributeValue))
	readOnly := MutabilityEnumTypeReadOnly
	actual := AttributeEnumTypeActual
	persistent := true
	constant := false
	fields := attributeFields(&value, &readOnly)
	fields.Type = &actual
	fields.Persistent = &persistent
	fields.Constant = &constant

	attribute := must[VariableAttributeType](t)(
		NewVariableAttributeType(fields),
	)
	if *attribute.Type() != actual || *attribute.Value() != value ||
		*attribute.Mutability() != readOnly || !*attribute.Persistent() ||
		*attribute.Constant() || attribute.CustomData() != nil {
		t.Errorf(errAccessorsFmt, attribute)
	}

	wantString(t, attribute.String(),
		"VariableAttributeType{type: Actual, value: 32, "+
			"mutability: ReadOnly, persistent: true, constant: false}")
}

func TestNewVariableAttributeType_WriteOnly(t *testing.T) {
	t.Parallel()

	writeOnly := MutabilityEnumTypeWriteOnly
	readWrite := MutabilityEnumTypeReadWrite

	_, err := NewVariableAttributeType(attributeFields(nil, &writeOnly))
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = NewVariableAttributeType(attributeFields(nil, &readWrite))
	requireFieldErrors(t, err, ErrEmptyValue, "value")

	_, err = NewVariableAttributeType(attributeFields(nil, nil))
	requireValidationError(t, err, ValidationError{
		Field:   "value",
		Type:    "string[0..2500]",
		Value:   "",
		Rule:    writeOnlyRule,
		Section: "Datatypes 2.50",
		Err:     ErrEmptyValue,
	})
}

func TestNewVariableAttributeType_Enumerations(t *testing.T) {
	t.Parallel()

	value := String2500{}
	mutability := MutabilityEnumType(testUnknownValue)
	fields := attributeFields(&value, &mutability)
	fields.Type = invalidAttribute()

	_, err := NewVariableAttributeType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "type", "mutability")
}

// characteristicsFields returns the fields of a VariableCharacteristicsType
// with dataType and valuesList.
func characteristicsFields(
	dataType DataEnumType,
	valuesList *String1000,
) VariableCharacteristicsTypeFields {
	return VariableCharacteristicsTypeFields{
		Unit:               nil,
		DataType:           dataType,
		MinLimit:           nil,
		MaxLimit:           nil,
		ValuesList:         valuesList,
		SupportsMonitoring: false,
		CustomData:         nil,
	}
}

func TestNewVariableCharacteristicsType(t *testing.T) {
	t.Parallel()

	unit := must[String16](t)(NewString16("A"))
	minimum := must[Decimal](t)(NewDecimal("6"))
	maximum := must[Decimal](t)(NewDecimal("32"))
	fields := characteristicsFields(DataEnumTypeDecimal, nil)
	fields.Unit = &unit
	fields.MinLimit = &minimum
	fields.MaxLimit = &maximum
	fields.SupportsMonitoring = true

	characteristics := must[VariableCharacteristicsType](t)(
		NewVariableCharacteristicsType(fields),
	)
	if *characteristics.Unit() != unit ||
		characteristics.DataType() != DataEnumTypeDecimal ||
		characteristics.MinLimit().String() != "6" ||
		characteristics.MaxLimit().String() != "32" ||
		characteristics.ValuesList() != nil ||
		!characteristics.SupportsMonitoring() ||
		characteristics.CustomData() != nil {
		t.Errorf(errAccessorsFmt, characteristics)
	}

	wantString(t, characteristics.String(),
		"VariableCharacteristicsType{unit: A, dataType: decimal, "+
			"minLimit: 6, maxLimit: 32, supportsMonitoring: true}")
}

func TestNewVariableCharacteristicsType_ValuesList(t *testing.T) {
	t.Parallel()

	values := must[String1000](t)(NewString1000("Low,High"))

	for _, dataType := range []DataEnumType{
		DataEnumTypeOptionList,
		DataEnumTypeMemberList,
		DataEnumTypeSequenceList,
	} {
		_, err := NewVariableCharacteristicsType(
			characteristicsFields(dataType, &values),
		)
		if err != nil {
			t.Errorf(errUnexpectedFmt, err)
		}

		_, err = NewVariableCharacteristicsType(
			characteristicsFields(dataType, nil),
		)
		requireValidationError(t, err, ValidationError{
			Field:   "valuesList",
			Type:    "string[0..1000]",
			Value:   "",
			Rule:    valuesListRule,
			Section: "Datatypes 2.51",
			Err:     ErrEmptyValue,
		})
	}
}

func TestNewVariableCharacteristicsType_DataType(t *testing.T) {
	t.Parallel()

	_, err := NewVariableCharacteristicsType(characteristicsFields("", nil))
	requireFieldErrors(t, err, ErrEmptyValue, "dataType")

	_, err = NewVariableCharacteristicsType(
		characteristicsFields(testUnknownValue, nil),
	)
	requireFieldErrors(t, err, ErrInvalidValue, "dataType")
}

// reportFields returns the fields of a ReportDataType with attributes.
func reportFields(
	t *testing.T,
	attributes []VariableAttributeType,
) ReportDataTypeFields {
	t.Helper()

	return ReportDataTypeFields{
		Component:               testComponent(t),
		Variable:                testVariable(t),
		VariableAttribute:       attributes,
		VariableCharacteristics: nil,
		CustomData:              nil,
	}
}

// testAttribute returns a VariableAttributeType with the value 32.
func testAttribute(t *testing.T) VariableAttributeType {
	t.Helper()

	value := must[String2500](t)(NewString2500(testAttributeValue))

	return must[VariableAttributeType](t)(
		NewVariableAttributeType(attributeFields(&value, nil)),
	)
}

func TestNewReportDataType(t *testing.T) {
	t.Parallel()

	attributes := []VariableAttributeType{testAttribute(t)}
	characteristics := must[VariableCharacteristicsType](t)(
		NewVariableCharacteristicsType(
			characteristicsFields(DataEnumTypeInteger, nil),
		),
	)
	fields := reportFields(t, attributes)
	fields.VariableCharacteristics = &characteristics

	report := must[ReportDataType](t)(NewReportDataType(fields))

	attributes[firstIndex] = VariableAttributeType{}
	returned := report.VariableAttribute()
	returned[firstIndex] = VariableAttributeType{}

	if report.Component().String() != testComponent(t).String() ||
		report.Variable().String() != testVariable(t).String() ||
		report.VariableAttribute()[firstIndex].String() !=
			testAttribute(t).String() ||
		report.VariableCharacteristics() == nil ||
		report.CustomData() != nil {
		t.Errorf(errAccessorsFmt, report)
	}

	wantString(t, report.String(),
		"ReportDataType{"+testComponentVariable+
			", variableAttribute: [1 item], variableCharacteristics: "+
			"VariableCharacteristicsType{dataType: integer, "+
			"supportsMonitoring: false}}")
}

func TestNewReportDataType_Count(t *testing.T) {
	t.Parallel()

	_, err := NewReportDataType(reportFields(t, nil))
	requireFieldErrors(t, err, ErrEmptyValue, "variableAttribute")

	attribute := testAttribute(t)
	tooMany := []VariableAttributeType{
		attribute, attribute, attribute, attribute, attribute,
	}
	_, err = NewReportDataType(reportFields(t, tooMany))
	requireValidationError(t, err, ValidationError{
		Field:   "variableAttribute",
		Type:    "VariableAttributeType",
		Value:   "5 items",
		Rule:    variableAttributeRule,
		Section: "Datatypes 2.38",
		Err:     ErrInvalidValue,
	})
}

func TestNewReportDataType_Items(t *testing.T) {
	t.Parallel()

	fields := reportFields(t, []VariableAttributeType{
		testAttribute(t), {},
	})
	fields.VariableCharacteristics = &VariableCharacteristicsType{}

	_, err := NewReportDataType(fields)
	requireFieldErrors(t, err, ErrEmptyValue,
		"variableAttribute[1].value", "variableCharacteristics.dataType")
}
