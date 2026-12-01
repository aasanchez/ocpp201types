package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GenericDeviceModelStatusEnumType("")

// GenericDeviceModelStatusEnumType is the OCPP 2.0.1 enumeration
// GenericDeviceModelStatusEnumType.
//
// Part 2 says that GenericDeviceModelStatusEnumType is used by:
// getBaseReport:GetBaseReportResponse,
// getMonitoringReport:GetMonitoringReportResponse,
// getReport:GetReportResponse, setMonitoringBase:SetMonitoringBaseResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.34
// GenericDeviceModelStatusEnumType.
type GenericDeviceModelStatusEnumType string

// [GenericDeviceModelStatusEnumType] values, as defined in OCPP 2.0.1 Edition
// 4, Part 2, Enumerations, section 3.34.
const (
	// GenericDeviceModelStatusEnumTypeAccepted is "Accepted": "Request has
	// been accepted and will be executed."
	GenericDeviceModelStatusEnumTypeAccepted GenericDeviceModelStatusEnumType = "Accepted"
	// GenericDeviceModelStatusEnumTypeRejected is "Rejected": "Request has
	// not been accepted and will not be executed."
	GenericDeviceModelStatusEnumTypeRejected GenericDeviceModelStatusEnumType = "Rejected"
	// GenericDeviceModelStatusEnumTypeNotSupported is "NotSupported": "The
	// content of the request message is not supported."
	GenericDeviceModelStatusEnumTypeNotSupported GenericDeviceModelStatusEnumType = "NotSupported"
	// GenericDeviceModelStatusEnumTypeEmptyResultSet is "EmptyResultSet": "If
	// the combination of received criteria result in an empty result set."
	GenericDeviceModelStatusEnumTypeEmptyResultSet GenericDeviceModelStatusEnumType = "EmptyResultSet"
)

// IsValid reports whether the value is one of the
// [GenericDeviceModelStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.34.
func (g GenericDeviceModelStatusEnumType) IsValid() bool {
	switch g {
	case GenericDeviceModelStatusEnumTypeAccepted,
		GenericDeviceModelStatusEnumTypeRejected,
		GenericDeviceModelStatusEnumTypeNotSupported,
		GenericDeviceModelStatusEnumTypeEmptyResultSet:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GenericDeviceModelStatusEnumType) String() string {
	return string(g)
}

// ParseGenericDeviceModelStatusEnumType returns the
// [GenericDeviceModelStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.34. The match is
// case-sensitive and input is not trimmed. For example,
// ParseGenericDeviceModelStatusEnumType("Accepted") returns
// GenericDeviceModelStatusEnumTypeAccepted, but
// ParseGenericDeviceModelStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GenericDeviceModelStatusEnumType values of section 3.34.
func ParseGenericDeviceModelStatusEnumType(
	input string,
) (GenericDeviceModelStatusEnumType, error) {
	return parseEnum[GenericDeviceModelStatusEnumType](
		input,
		"GenericDeviceModelStatusEnumType",
		"Enumerations 3.34",
	)
}
