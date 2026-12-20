//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testSeverity is a valid severity.
	testSeverity = 5
	// testBadSeverity is a severity above the range 0 to 9.
	testBadSeverity = 10
	// testMonitorValue is the value of a monitor.
	testMonitorValue = "230"
	// testLocation is a URL of a firmware file or a log location.
	testLocation = "https://example.com/fw.bin"
	// testMonitorId is the id of a monitor.
	testMonitorId = 7
)

// monitoringFields returns the fields of a VariableMonitoringType with the
// type UpperThreshold and the severity testSeverity.
func monitoringFields(t *testing.T) VariableMonitoringTypeFields {
	t.Helper()

	return VariableMonitoringTypeFields{
		Id:          mustInteger(t, oneItem),
		Transaction: false,
		Value:       must[Decimal](t)(NewDecimal(testMonitorValue)),
		Type:        MonitorEnumTypeUpperThreshold,
		Severity:    mustInteger(t, testSeverity),
		CustomData:  nil,
	}
}

// testMessage returns a MessageContentType in UTF8 with the content
// "Welcome".
func testMessage(t *testing.T) MessageContentType {
	t.Helper()

	return must[MessageContentType](t)(NewMessageContentType(
		MessageContentTypeFields{
			Format:     MessageFormatEnumTypeUTF8,
			Language:   nil,
			Content:    must[String512](t)(NewString512("Welcome")),
			CustomData: nil,
		},
	))
}

func TestNewVariableMonitoringType(t *testing.T) {
	t.Parallel()

	fields := monitoringFields(t)
	monitoring := must[VariableMonitoringType](t)(
		NewVariableMonitoringType(fields),
	)

	if monitoring.Id() != fields.Id || monitoring.Transaction() ||
		monitoring.Value() != fields.Value ||
		monitoring.Type() != MonitorEnumTypeUpperThreshold ||
		monitoring.Severity() != fields.Severity ||
		monitoring.CustomData() != nil {
		t.Errorf(errAccessorsFmt, monitoring)
	}

	wantString(t, monitoring.String(),
		"VariableMonitoringType{id: 1, transaction: false, value: 230, "+
			"type: UpperThreshold, severity: 5}")

	fields.Type = ""
	fields.Severity = mustInteger(t, testBadSeverity)
	_, err := NewVariableMonitoringType(fields)
	requireFields(t, err, monitorTypeField, severityField)

	fields = monitoringFields(t)
	fields.Severity = mustInteger(t, testNegative)
	_, err = NewVariableMonitoringType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   severityField,
		Type:    integerType,
		Value:   "-1",
		Rule:    severityRule,
		Section: variableMonitoringSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewMonitoringDataType(t *testing.T) {
	t.Parallel()

	monitoring := must[VariableMonitoringType](t)(
		NewVariableMonitoringType(monitoringFields(t)),
	)
	data := must[MonitoringDataType](t)(NewMonitoringDataType(
		MonitoringDataTypeFields{
			Component:          testComponent(t),
			Variable:           testVariable(t),
			VariableMonitoring: []VariableMonitoringType{monitoring},
			CustomData:         nil,
		},
	))

	if data.Component() != testComponent(t) ||
		data.Variable() != testVariable(t) ||
		len(data.VariableMonitoring()) != oneItem ||
		data.CustomData() != nil {
		t.Errorf(errAccessorsFmt, data)
	}

	wantString(t, data.String(),
		"MonitoringDataType{"+testComponentVariable+
			", variableMonitoring: [1 item]}")

	_, err := NewMonitoringDataType(MonitoringDataTypeFields{
		Component:          ComponentType{},
		Variable:           VariableType{},
		VariableMonitoring: nil,
		CustomData:         nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   variableMonitoringField,
		Type:    "VariableMonitoringType",
		Value:   "",
		Rule:    variableMonitoringRule,
		Section: "Datatypes 2.34",
		Err:     ErrEmptyValue,
	})

	_, err = NewMonitoringDataType(MonitoringDataTypeFields{
		Component:          ComponentType{},
		Variable:           VariableType{},
		VariableMonitoring: []VariableMonitoringType{monitoring, {}},
		CustomData:         nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, "variableMonitoring[1].type")
}

func TestNewSetMonitoringDataType(t *testing.T) {
	t.Parallel()

	monitorId := mustInteger(t, testMonitorId)
	transaction := true
	value := must[Decimal](t)(NewDecimal(testMonitorValue))
	data := must[SetMonitoringDataType](t)(NewSetMonitoringDataType(
		SetMonitoringDataTypeFields{
			Id:          &monitorId,
			Transaction: &transaction,
			Value:       value,
			Type:        MonitorEnumTypeDelta,
			Severity:    mustInteger(t, testSeverity),
			Component:   testComponent(t),
			Variable:    testVariable(t),
			CustomData:  nil,
		},
	))

	if *data.Id() != monitorId || !*data.Transaction() ||
		data.Value() != value || data.Type() != MonitorEnumTypeDelta ||
		data.Severity().Value() != testSeverity ||
		data.Component() != testComponent(t) ||
		data.Variable() != testVariable(t) || data.CustomData() != nil {
		t.Errorf(errAccessorsFmt, data)
	}

	wantString(t, data.String(),
		"SetMonitoringDataType{id: 7, transaction: true, value: 230, "+
			"type: Delta, severity: 5, "+testComponentVariable+"}")

	_, err := NewSetMonitoringDataType(SetMonitoringDataTypeFields{
		Id:          nil,
		Transaction: nil,
		Value:       Decimal{},
		Type:        testUnknownValue,
		Severity:    mustInteger(t, testBadSeverity),
		Component:   ComponentType{},
		Variable:    VariableType{},
		CustomData:  nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue, monitorTypeField,
		severityField)
}

// resultFields returns the fields of a SetMonitoringResultType with the
// status Accepted, the id testMonitorId and no other optional field.
func resultFields(t *testing.T) SetMonitoringResultTypeFields {
	t.Helper()

	id := mustInteger(t, testMonitorId)

	return SetMonitoringResultTypeFields{
		Id:         &id,
		Status:     SetMonitoringStatusEnumTypeAccepted,
		Type:       MonitorEnumTypeUpperThreshold,
		Severity:   mustInteger(t, testSeverity),
		Component:  testComponent(t),
		Variable:   testVariable(t),
		StatusInfo: nil,
		CustomData: nil,
	}
}

func TestNewSetMonitoringResultType(t *testing.T) {
	t.Parallel()

	info := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     must[String20](t)(NewString20("OK")),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	fields := resultFields(t)
	fields.StatusInfo = &info

	result := must[SetMonitoringResultType](t)(
		NewSetMonitoringResultType(fields),
	)
	if *result.Id() != *fields.Id ||
		result.Status() != SetMonitoringStatusEnumTypeAccepted ||
		result.Type() != MonitorEnumTypeUpperThreshold ||
		result.Severity() != fields.Severity ||
		result.Component() != testComponent(t) ||
		result.Variable() != testVariable(t) ||
		result.StatusInfo() == nil || result.CustomData() != nil {
		t.Errorf(errAccessorsFmt, result)
	}

	wantString(t, result.String(),
		"SetMonitoringResultType{id: 7, status: Accepted, "+
			"type: UpperThreshold, severity: 5, "+testComponentVariable+
			", statusInfo: StatusInfoType{reasonCode: OK}}")
}

func TestNewSetMonitoringResultType_Rules(t *testing.T) {
	t.Parallel()

	fields := resultFields(t)
	fields.Status = SetMonitoringStatusEnumTypeRejected
	fields.Id = nil
	_ = must[SetMonitoringResultType](t)(NewSetMonitoringResultType(fields))

	fields = resultFields(t)
	fields.Status = SetMonitoringStatusEnumTypeRejected
	_, err := NewSetMonitoringResultType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   "id",
		Type:    integerType,
		Value:   "7",
		Rule:    monitorIdRule,
		Section: setMonitoringResultSection,
		Err:     ErrInvalidValue,
	})

	fields = resultFields(t)
	fields.Id = nil
	fields.Status = ""
	fields.Type = ""
	fields.Severity = mustInteger(t, testBadSeverity)
	_, err = NewSetMonitoringResultType(fields)
	requireFields(t, err, "status", monitorTypeField, severityField)
}

func TestNewClearMonitoringResultType(t *testing.T) {
	t.Parallel()

	info := NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     must[String20](t)(NewString20("NotFound")),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	result := must[ClearMonitoringResultType](t)(NewClearMonitoringResultType(
		ClearMonitoringResultTypeFields{
			Status:     ClearMonitoringStatusEnumTypeNotFound,
			Id:         mustInteger(t, testMonitorId),
			StatusInfo: &info,
			CustomData: nil,
		},
	))

	if result.Status() != ClearMonitoringStatusEnumTypeNotFound ||
		result.Id().Value() != testMonitorId || result.StatusInfo() == nil ||
		result.CustomData() != nil {
		t.Errorf(errAccessorsFmt, result)
	}

	wantString(t, result.String(),
		"ClearMonitoringResultType{status: NotFound, id: 7, "+
			"statusInfo: StatusInfoType{reasonCode: NotFound}}")

	_, err := NewClearMonitoringResultType(ClearMonitoringResultTypeFields{
		Status:     "",
		Id:         Integer{},
		StatusInfo: nil,
		CustomData: nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, "status")
}

func TestNewEventDataType(t *testing.T) {
	t.Parallel()

	timestamp := must[DateTime](t)(NewDateTime(testTimestamp))
	cause := mustInteger(t, oneItem)
	code := must[String50](t)(NewString50("E1"))
	info := must[String500](t)(NewString500("detail"))
	cleared := true
	transaction := must[IdentifierString36](t)(
		NewIdentifierString36(testTransactionId),
	)
	monitorId := mustInteger(t, testMonitorId)
	event := must[EventDataType](t)(NewEventDataType(EventDataTypeFields{
		EventId:               mustInteger(t, twoItems),
		Timestamp:             timestamp,
		Trigger:               EventTriggerEnumTypeDelta,
		Cause:                 &cause,
		ActualValue:           must[String2500](t)(NewString2500("100")),
		TechCode:              &code,
		TechInfo:              &info,
		Cleared:               &cleared,
		TransactionId:         &transaction,
		VariableMonitoringId:  &monitorId,
		EventNotificationType: EventNotificationEnumTypeCustomMonitor,
		Component:             testComponent(t),
		Variable:              testVariable(t),
		CustomData:            nil,
	}))

	checkEvent(t, event)

	if *event.Cause() != cause || *event.TechCode() != code ||
		*event.TechInfo() != info || !*event.Cleared() ||
		*event.TransactionId() != transaction ||
		*event.VariableMonitoringId() != monitorId {
		t.Errorf(errAccessorsFmt, event)
	}

	wantString(t, event.String(),
		"EventDataType{eventId: 2, timestamp: 2024-01-15T10:30:00Z, "+
			"trigger: Delta, cause: 1, actualValue: 100, techCode: E1, "+
			"techInfo: detail, cleared: true, transactionId: TX-0001, "+
			"variableMonitoringId: 7, eventNotificationType: CustomMonitor, "+
			testComponentVariable+"}")

	_, err := NewEventDataType(EventDataTypeFields{})
	requireFieldErrors(t, err, ErrEmptyValue, triggerField,
		eventNotificationTypeField)
}

// checkEvent fails the test unless the required fields of event hold the
// values of TestNewEventDataType.
func checkEvent(t *testing.T, event EventDataType) {
	t.Helper()

	if event.EventId().Value() != twoItems ||
		event.Timestamp().String() != testTimestamp ||
		event.Trigger() != EventTriggerEnumTypeDelta ||
		event.ActualValue().Value() != "100" ||
		event.EventNotificationType() !=
			EventNotificationEnumTypeCustomMonitor ||
		event.Component() != testComponent(t) ||
		event.Variable() != testVariable(t) || event.CustomData() != nil {
		t.Errorf(errAccessorsFmt, event)
	}
}

func TestNewFirmwareType(t *testing.T) {
	t.Parallel()

	location := must[String512](t)(NewString512(testLocation))
	retrieve := must[DateTime](t)(NewDateTime(testTimestamp))
	certificate := must[String5500](t)(NewString5500("-----BEGIN"))
	signature := must[String800](t)(NewString800("c2ln"))
	firmware := NewFirmwareType(FirmwareTypeFields{
		Location:           location,
		RetrieveDateTime:   retrieve,
		InstallDateTime:    &retrieve,
		SigningCertificate: &certificate,
		Signature:          &signature,
		CustomData:         nil,
	})

	if firmware.Location() != location ||
		firmware.RetrieveDateTime() != retrieve ||
		*firmware.InstallDateTime() != retrieve ||
		*firmware.SigningCertificate() != certificate ||
		*firmware.Signature() != signature || firmware.CustomData() != nil {
		t.Errorf(errAccessorsFmt, firmware)
	}

	wantString(t, firmware.String(),
		"FirmwareType{location: https://example.com/fw.bin, "+
			"retrieveDateTime: 2024-01-15T10:30:00Z, "+
			"installDateTime: 2024-01-15T10:30:00Z, "+
			"signingCertificate: [10 bytes], signature: [4 bytes]}")
}

func TestNewLogParametersType(t *testing.T) {
	t.Parallel()

	location := must[String512](t)(NewString512(testLocation))
	oldest := must[DateTime](t)(NewDateTime(testTimestamp))
	parameters := NewLogParametersType(LogParametersTypeFields{
		RemoteLocation:  location,
		OldestTimestamp: &oldest,
		LatestTimestamp: &oldest,
		CustomData:      nil,
	})

	if parameters.RemoteLocation() != location ||
		*parameters.OldestTimestamp() != oldest ||
		*parameters.LatestTimestamp() != oldest ||
		parameters.CustomData() != nil {
		t.Errorf(errAccessorsFmt, parameters)
	}

	wantString(t, parameters.String(),
		"LogParametersType{remoteLocation: https://example.com/fw.bin, "+
			"oldestTimestamp: 2024-01-15T10:30:00Z, "+
			"latestTimestamp: 2024-01-15T10:30:00Z}")
}

func TestNewMessageInfoType(t *testing.T) {
	t.Parallel()

	state := MessageStateEnumTypeIdle
	start := must[DateTime](t)(NewDateTime(testTimestamp))
	transaction := must[IdentifierString36](t)(
		NewIdentifierString36(testTransactionId),
	)
	display := testComponent(t)
	info := must[MessageInfoType](t)(NewMessageInfoType(MessageInfoTypeFields{
		Id:            mustInteger(t, testZero),
		Priority:      MessagePriorityEnumTypeInFront,
		State:         &state,
		StartDateTime: &start,
		EndDateTime:   &start,
		TransactionId: &transaction,
		Message:       testMessage(t),
		Display:       &display,
		CustomData:    nil,
	}))

	if info.Id().Value() != testZero ||
		info.Priority() != MessagePriorityEnumTypeInFront ||
		*info.State() != state || *info.StartDateTime() != start ||
		*info.EndDateTime() != start ||
		*info.TransactionId() != transaction ||
		info.Message().String() != testMessage(t).String() ||
		*info.Display() != display || info.CustomData() != nil {
		t.Errorf(errAccessorsFmt, info)
	}

	wantString(t, info.String(),
		"MessageInfoType{id: 0, priority: InFront, state: Idle, "+
			"startDateTime: 2024-01-15T10:30:00Z, "+
			"endDateTime: 2024-01-15T10:30:00Z, transactionId: TX-0001, "+
			"message: MessageContentType{format: UTF8, content: Welcome}, "+
			"display: ComponentType{name: EVSE}}")
}

func TestNewMessageInfoType_Rules(t *testing.T) {
	t.Parallel()

	state := MessageStateEnumType(testUnknownValue)
	_, err := NewMessageInfoType(MessageInfoTypeFields{
		Id:            mustInteger(t, testNegative),
		Priority:      "",
		State:         &state,
		StartDateTime: nil,
		EndDateTime:   nil,
		TransactionId: nil,
		Message:       MessageContentType{},
		Display:       nil,
		CustomData:    nil,
	})
	requireFields(t, err, "id", "priority", "state", "message.format")

	found := ValidationErrors(err)
	if found[firstIndex].Rule != messageInfoIdRule ||
		found[firstIndex].Section != messageInfoSection {
		t.Errorf("id error = %+v", *found[firstIndex])
	}
}
