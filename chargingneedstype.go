package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingNeedsType)(nil)

const (
	// requestedEnergyTransferField is the spec name of the field
	// requestedEnergyTransfer.
	requestedEnergyTransferField = "requestedEnergyTransfer"
)

// ChargingNeedsTypeFields holds the validated fields of a
// [ChargingNeedsType] (section 2.8). Build each field with its own
// constructor; [NewChargingNeedsType] checks them.
type ChargingNeedsTypeFields struct {
	// RequestedEnergyTransfer is requestedEnergyTransfer,
	// [EnergyTransferModeEnumType], 1..1 (section 3.30). Spec: "Required.
	// Mode of energy transfer requested by the EV."
	RequestedEnergyTransfer EnergyTransferModeEnumType
	// DepartureTime is departureTime, dateTime, 0..1. Spec: "Optional.
	// Estimated departure time of the EV." Set it to nil to leave the field
	// absent.
	DepartureTime *DateTime
	// AcChargingParameters is acChargingParameters,
	// [ACChargingParametersType], 0..1 (section 2.1). Spec: "Optional. EV
	// AC charging parameters." Set it to nil to leave the field absent.
	AcChargingParameters *ACChargingParametersType
	// DcChargingParameters is dcChargingParameters,
	// [DCChargingParametersType], 0..1 (section 2.21). Spec: "Optional. EV
	// DC charging parameters" Set it to nil to leave the field absent.
	DcChargingParameters *DCChargingParametersType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingNeedsType is the OCPP 2.0.1 class ChargingNeedsType. Section 2.8
// gives it no description; it is used by NotifyEVChargingNeedsRequest.
//
// Fields: requestedEnergyTransfer ([EnergyTransferModeEnumType], 1..1),
// departureTime (dateTime, 0..1), acChargingParameters
// ([ACChargingParametersType], 0..1), dcChargingParameters
// ([DCChargingParametersType], 0..1) and customData ([CustomDataType],
// 0..1).
//
// The zero value ChargingNeedsType{} is not valid: it has no
// requestedEnergyTransfer.
//
// Not checked, because section 2.8 states no rule for it: whether the
// parameters match the requested energy transfer, for example
// dcChargingParameters for "DC".
//
// Do not compare two ChargingNeedsType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.8
// ChargingNeedsType.
type ChargingNeedsType struct {
	requestedEnergyTransfer EnergyTransferModeEnumType
	departureTime           *DateTime
	acChargingParameters    *ACChargingParametersType
	dcChargingParameters    *DCChargingParametersType
	customData              *CustomDataType
}

// NewChargingNeedsType creates a new [ChargingNeedsType] from validated
// fields.
//
// It returns a [*ValidationError] for the field "requestedEnergyTransfer"
// if:
//   - RequestedEnergyTransfer is not an [EnergyTransferModeEnumType] value
//     (sections 2.8 and 3.30): "Required". An empty value wraps
//     [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
//
// AcChargingParameters and DcChargingParameters need no check: every
// [ACChargingParametersType] and [DCChargingParametersType] value,
// including the zero values, is valid.
func NewChargingNeedsType(
	fields ChargingNeedsTypeFields,
) (ChargingNeedsType, error) {
	err := requiredEnum(
		requestedEnergyTransferField,
		"EnergyTransferModeEnumType",
		fields.RequestedEnergyTransfer,
		"Required. Mode of energy transfer requested by the EV.",
		"Datatypes 2.8",
		"Enumerations 3.30",
	)
	if err != nil {
		return ChargingNeedsType{}, err
	}

	return ChargingNeedsType{
		requestedEnergyTransfer: fields.RequestedEnergyTransfer,
		departureTime:           copyPointer(fields.DepartureTime),
		acChargingParameters:    copyPointer(fields.AcChargingParameters),
		dcChargingParameters:    copyPointer(fields.DcChargingParameters),
		customData:              copyPointer(fields.CustomData),
	}, nil
}

// RequestedEnergyTransfer returns requestedEnergyTransfer (section 2.8).
func (c ChargingNeedsType) RequestedEnergyTransfer() EnergyTransferModeEnumType {
	return c.requestedEnergyTransfer
}

// DepartureTime returns a copy of departureTime (section 2.8), or nil if
// the field is absent.
func (c ChargingNeedsType) DepartureTime() *DateTime {
	return copyPointer(c.departureTime)
}

// AcChargingParameters returns a copy of acChargingParameters (section
// 2.8), or nil if the field is absent.
func (c ChargingNeedsType) AcChargingParameters() *ACChargingParametersType {
	return copyPointer(c.acChargingParameters)
}

// DcChargingParameters returns a copy of dcChargingParameters (section
// 2.8), or nil if the field is absent.
func (c ChargingNeedsType) DcChargingParameters() *DCChargingParametersType {
	return copyPointer(c.dcChargingParameters)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingNeedsType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingNeedsType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ChargingNeedsType{requestedEnergyTransfer: DC,
//	dcChargingParameters: DCChargingParametersType{evMaxCurrent: 200,
//	evMaxVoltage: 800}}
//
// The format may change between releases; do not parse it.
func (c ChargingNeedsType) String() string {
	text := newClassText("ChargingNeedsType")
	text.add(
		requestedEnergyTransferField,
		c.requestedEnergyTransfer.String(),
	)
	addOptional(text, "departureTime", c.departureTime)
	addOptional(text, "acChargingParameters", c.acChargingParameters)
	addOptional(text, "dcChargingParameters", c.dcChargingParameters)
	addOptional(text, "customData", c.customData)

	return text.String()
}
