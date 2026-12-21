//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

// FuzzParseEnum checks that every Parse<Type> function of the 88
// enumerations of Part 2 accepts input if and only if IsValid accepts the
// same string, returns the input unchanged on success, and returns the
// zero value on failure. The error wraps ErrEmptyValue for an empty input
// and ErrInvalidValue for any other input.
//
//nolint:funlen,revive // One flat list is easiest to check against the spec.
func FuzzParseEnum(f *testing.F) {
	f.Add("Accepted")
	f.Add("accepted")
	f.Add("")
	f.Add(" Available")
	f.Add("Energy.Active.Import.Register")
	f.Add("ISO14443")
	f.Add("eMAID")
	f.Add("L1-N")
	f.Add("SOAP")
	f.Add("UnknownVendorId")

	f.Fuzz(func(t *testing.T, input string) {
		skipLarge(t, input)

		checkParse(t, input, types.ParseAPNAuthenticationEnumType)
		checkParse(t, input, types.ParseAttributeEnumType)
		checkParse(t, input, types.ParseAuthorizationStatusEnumType)
		checkParse(t, input, types.ParseAuthorizeCertificateStatusEnumType)
		checkParse(t, input, types.ParseBootReasonEnumType)
		checkParse(t, input, types.ParseCancelReservationStatusEnumType)
		checkParse(t, input, types.ParseCertificateActionEnumType)
		checkParse(t, input, types.ParseCertificateSignedStatusEnumType)
		checkParse(t, input, types.ParseCertificateSigningUseEnumType)
		checkParse(t, input, types.ParseChangeAvailabilityStatusEnumType)
		checkParse(t, input, types.ParseChargingLimitSourceEnumType)
		checkParse(t, input, types.ParseChargingProfileKindEnumType)
		checkParse(t, input, types.ParseChargingProfilePurposeEnumType)
		checkParse(t, input, types.ParseChargingProfileStatusEnumType)
		checkParse(t, input, types.ParseChargingRateUnitEnumType)
		checkParse(t, input, types.ParseChargingStateEnumType)
		checkParse(t, input, types.ParseClearCacheStatusEnumType)
		checkParse(t, input, types.ParseClearChargingProfileStatusEnumType)
		checkParse(t, input, types.ParseClearMessageStatusEnumType)
		checkParse(t, input, types.ParseClearMonitoringStatusEnumType)
		checkParse(t, input, types.ParseComponentCriterionEnumType)
		checkParse(t, input, types.ParseConnectorEnumType)
		checkParse(t, input, types.ParseConnectorStatusEnumType)
		checkParse(t, input, types.ParseCostKindEnumType)
		checkParse(t, input, types.ParseCustomerInformationStatusEnumType)
		checkParse(t, input, types.ParseDataEnumType)
		checkParse(t, input, types.ParseDataTransferStatusEnumType)
		checkParse(t, input, types.ParseDeleteCertificateStatusEnumType)
		checkParse(t, input, types.ParseDisplayMessageStatusEnumType)
		checkParse(t, input, types.ParseEnergyTransferModeEnumType)
		checkParse(t, input, types.ParseEventNotificationEnumType)
		checkParse(t, input, types.ParseEventTriggerEnumType)
		checkParse(t, input, types.ParseFirmwareStatusEnumType)
		checkParse(t, input, types.ParseGenericDeviceModelStatusEnumType)
		checkParse(t, input, types.ParseGenericStatusEnumType)
		checkParse(t, input, types.ParseGetCertificateIdUseEnumType)
		checkParse(t, input, types.ParseGetCertificateStatusEnumType)
		checkParse(t, input, types.ParseGetChargingProfileStatusEnumType)
		checkParse(t, input, types.ParseGetDisplayMessagesStatusEnumType)
		checkParse(t, input, types.ParseGetInstalledCertificateStatusEnumType)
		checkParse(t, input, types.ParseGetVariableStatusEnumType)
		checkParse(t, input, types.ParseHashAlgorithmEnumType)
		checkParse(t, input, types.ParseIdTokenEnumType)
		checkParse(t, input, types.ParseInstallCertificateStatusEnumType)
		checkParse(t, input, types.ParseInstallCertificateUseEnumType)
		checkParse(t, input, types.ParseIso15118EVCertificateStatusEnumType)
		checkParse(t, input, types.ParseLocationEnumType)
		checkParse(t, input, types.ParseLogEnumType)
		checkParse(t, input, types.ParseLogStatusEnumType)
		checkParse(t, input, types.ParseMeasurandEnumType)
		checkParse(t, input, types.ParseMessageFormatEnumType)
		checkParse(t, input, types.ParseMessagePriorityEnumType)
		checkParse(t, input, types.ParseMessageStateEnumType)
		checkParse(t, input, types.ParseMessageTriggerEnumType)
		checkParse(t, input, types.ParseMonitorEnumType)
		checkParse(t, input, types.ParseMonitoringBaseEnumType)
		checkParse(t, input, types.ParseMonitoringCriterionEnumType)
		checkParse(t, input, types.ParseMutabilityEnumType)
		checkParse(t, input, types.ParseNotifyEVChargingNeedsStatusEnumType)
		checkParse(t, input, types.ParseOCPPInterfaceEnumType)
		checkParse(t, input, types.ParseOCPPTransportEnumType)
		checkParse(t, input, types.ParseOCPPVersionEnumType)
		checkParse(t, input, types.ParseOperationalStatusEnumType)
		checkParse(t, input, types.ParsePhaseEnumType)
		checkParse(t, input, types.ParsePublishFirmwareStatusEnumType)
		checkParse(t, input, types.ParseReadingContextEnumType)
		checkParse(t, input, types.ParseReasonEnumType)
		checkParse(t, input, types.ParseRecurrencyKindEnumType)
		checkParse(t, input, types.ParseRegistrationStatusEnumType)
		checkParse(t, input, types.ParseReportBaseEnumType)
		checkParse(t, input, types.ParseRequestStartStopStatusEnumType)
		checkParse(t, input, types.ParseReservationUpdateStatusEnumType)
		checkParse(t, input, types.ParseReserveNowStatusEnumType)
		checkParse(t, input, types.ParseResetEnumType)
		checkParse(t, input, types.ParseResetStatusEnumType)
		checkParse(t, input, types.ParseSendLocalListStatusEnumType)
		checkParse(t, input, types.ParseSetMonitoringStatusEnumType)
		checkParse(t, input, types.ParseSetNetworkProfileStatusEnumType)
		checkParse(t, input, types.ParseSetVariableStatusEnumType)
		checkParse(t, input, types.ParseTransactionEventEnumType)
		checkParse(t, input, types.ParseTriggerMessageStatusEnumType)
		checkParse(t, input, types.ParseTriggerReasonEnumType)
		checkParse(t, input, types.ParseUnlockStatusEnumType)
		checkParse(t, input, types.ParseUnpublishFirmwareStatusEnumType)
		checkParse(t, input, types.ParseUpdateEnumType)
		checkParse(t, input, types.ParseUpdateFirmwareStatusEnumType)
		checkParse(t, input, types.ParseUploadLogStatusEnumType)
		checkParse(t, input, types.ParseVPNEnumType)
	})
}

// checkParse compares one Parse<Type> function with the IsValid method of
// its type for the same input.
func checkParse[T interface {
	~string
	IsValid() bool
}](
	t *testing.T,
	input string,
	parse func(string) (T, error),
) {
	t.Helper()

	value, err := parse(input)

	if T(input).IsValid() {
		checkParseAccepted(t, input, string(value), err)

		return
	}

	wantErr, otherErr := types.ErrInvalidValue, types.ErrEmptyValue
	if input == "" {
		wantErr, otherErr = types.ErrEmptyValue, types.ErrInvalidValue
	}

	if !errors.Is(err, wantErr) || errors.Is(err, otherErr) {
		t.Fatalf("Parse(%q) error = %v, want %v only", input, err, wantErr)
	}

	if value != "" {
		t.Fatalf("Parse(%q) = %q, want zero value on error", input, value)
	}
}

// checkParseAccepted checks that a Parse<Type> function returned a valid
// input unchanged and no error.
func checkParseAccepted(t *testing.T, input, value string, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("Parse(%q) error = %v, want nil", input, err)
	}

	if value != input {
		t.Fatalf("Parse(%q) = %q, want input unchanged", input, value)
	}
}
