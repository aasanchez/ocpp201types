package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SignedMeterValueType)(nil)

// SignedMeterValueTypeFields holds the validated fields of a
// [SignedMeterValueType] (section 2.46). Build each field with its own
// constructor.
type SignedMeterValueTypeFields struct {
	// SignedMeterData is signedMeterData, string[0..2500], 1..1. Spec:
	// "Required. Base64 encoded, contains the signed data which might
	// contain more then just the meter value. It can contain information
	// like timestamps, reference to a customer etc."
	SignedMeterData String2500
	// SigningMethod is signingMethod, string[0..50], 1..1. Spec: "Required.
	// Method used to create the digital signature."
	SigningMethod String50
	// EncodingMethod is encodingMethod, string[0..50], 1..1. Spec:
	// "Required. Method used to encode the meter values before applying the
	// digital signature algorithm."
	EncodingMethod String50
	// PublicKey is publicKey, string[0..2500], 1..1. Spec: "Required. Base64
	// encoded, sending depends on configuration variable
	// PublicKeyWithSignedMeterValue."
	PublicKey String2500
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SignedMeterValueType is the OCPP 2.0.1 class SignedMeterValueType:
// "Represent a signed version of the meter value."
//
// Fields: signedMeterData (string[0..2500], 1..1), signingMethod
// (string[0..50], 1..1), encodingMethod (string[0..50], 1..1), publicKey
// (string[0..2500], 1..1) and customData ([CustomDataType], 0..1).
//
// Not checked, because section 2.46 describes the values but states no
// rule for them: the Base64 form of signedMeterData and publicKey. Every
// SignedMeterValueType, including the zero value SignedMeterValueType{},
// is valid.
//
// Do not compare two SignedMeterValueType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.46
// SignedMeterValueType.
type SignedMeterValueType struct {
	signedMeterData String2500
	signingMethod   String50
	encodingMethod  String50
	publicKey       String2500
	customData      *CustomDataType
}

// NewSignedMeterValueType creates a new [SignedMeterValueType] from
// validated fields (section 2.46). It cannot fail: section 2.46 states no
// rule beyond the field types, which the field constructors check.
func NewSignedMeterValueType(
	fields SignedMeterValueTypeFields,
) SignedMeterValueType {
	return SignedMeterValueType{
		signedMeterData: fields.SignedMeterData,
		signingMethod:   fields.SigningMethod,
		encodingMethod:  fields.EncodingMethod,
		publicKey:       fields.PublicKey,
		customData:      copyPointer(fields.CustomData),
	}
}

// SignedMeterData returns signedMeterData (section 2.46).
func (s SignedMeterValueType) SignedMeterData() String2500 {
	return s.signedMeterData
}

// SigningMethod returns signingMethod (section 2.46).
func (s SignedMeterValueType) SigningMethod() String50 {
	return s.signingMethod
}

// EncodingMethod returns encodingMethod (section 2.46).
func (s SignedMeterValueType) EncodingMethod() String50 {
	return s.encodingMethod
}

// PublicKey returns publicKey (section 2.46).
func (s SignedMeterValueType) PublicKey() String2500 {
	return s.publicKey
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SignedMeterValueType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SignedMeterValueType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. It writes signedMeterData and publicKey by their length only,
// because they can hold up to 2500 characters. For example:
//
//	SignedMeterValueType{signedMeterData: [120 bytes],
//		signingMethod: ECDSA-secp256r1-SHA256, encodingMethod: OCMF,
//		publicKey: [88 bytes]}
//
// The format may change between releases; do not parse it.
func (s SignedMeterValueType) String() string {
	text := newClassText("SignedMeterValueType")
	text.size("signedMeterData", s.signedMeterData.Value())
	text.add("signingMethod", s.signingMethod.String())
	text.add("encodingMethod", s.encodingMethod.String())
	text.size("publicKey", s.publicKey.Value())
	addOptional(text, "customData", s.customData)

	return text.String()
}
