package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*OCSPRequestDataType)(nil)

// ocspRequestDataSection is the section of Part 2 that defines
// OCSPRequestDataType.
const ocspRequestDataSection = "Datatypes 2.36"

// OCSPRequestDataTypeFields holds the validated fields of an
// [OCSPRequestDataType] (section 2.36). Build each field with its own
// constructor; [NewOCSPRequestDataType] checks them.
type OCSPRequestDataTypeFields struct {
	// HashAlgorithm is hashAlgorithm, [HashAlgorithmEnumType], 1..1
	// (section 3.42). Spec: "Required. Used algorithms for the hashes
	// provided."
	HashAlgorithm HashAlgorithmEnumType
	// IssuerNameHash is issuerNameHash, identifierString[0..128], 1..1.
	// Spec: "Required. The hash of the issuer’s distinguished name (DN),
	// that must be calculated over the DER encoding of the issuer’s name
	// field in the certificate being checked."
	IssuerNameHash IdentifierString128
	// IssuerKeyHash is issuerKeyHash, string[0..128], 1..1. Spec:
	// "Required. The hash of the DER encoded public key: the value
	// (excluding tag and length) of the subject public key field in the
	// issuer’s certificate."
	IssuerKeyHash String128
	// SerialNumber is serialNumber, identifierString[0..40], 1..1. Spec:
	// "Required. The string representation of the hexadecimal value of the
	// serial number without the prefix "0x" and without leading zeroes."
	SerialNumber IdentifierString40
	// ResponderURL is responderURL, string[0..512], 1..1. Spec: "Required.
	// This contains the responder URL (Case insensitive)."
	ResponderURL String512
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// OCSPRequestDataType is the OCPP 2.0.1 class OCSPRequestDataType. Section
// 2.36 gives it no description; it holds the data of an OCSP request for
// one certificate.
//
// Fields: hashAlgorithm ([HashAlgorithmEnumType], 1..1), issuerNameHash
// (identifierString[0..128], 1..1), issuerKeyHash (string[0..128], 1..1),
// serialNumber (identifierString[0..40], 1..1), responderURL
// (string[0..512], 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value OCSPRequestDataType{} is not valid: it has no
// hashAlgorithm.
//
// Not checked, because section 2.36 describes the values but states no
// rule for them: the hexadecimal form of the hashes, the form of
// serialNumber ("without the prefix "0x" and without leading zeroes") and
// the form of responderURL.
//
// Do not compare two OCSPRequestDataType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.36
// OCSPRequestDataType.
type OCSPRequestDataType struct {
	hashAlgorithm  HashAlgorithmEnumType
	issuerNameHash IdentifierString128
	issuerKeyHash  String128
	serialNumber   IdentifierString40
	responderURL   String512
	customData     *CustomDataType
}

// NewOCSPRequestDataType creates a new [OCSPRequestDataType] from validated
// fields.
//
// It returns a [*ValidationError] for the field "hashAlgorithm" if:
//   - HashAlgorithm is not a [HashAlgorithmEnumType] value (sections 2.36
//     and 3.42): "Required". An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
func NewOCSPRequestDataType(
	fields OCSPRequestDataTypeFields,
) (OCSPRequestDataType, error) {
	err := requiredEnum(
		hashAlgorithmField,
		hashAlgorithmType,
		fields.HashAlgorithm,
		hashAlgorithmRule,
		ocspRequestDataSection,
		hashAlgorithmSection,
	)
	if err != nil {
		return OCSPRequestDataType{}, err
	}

	return OCSPRequestDataType{
		hashAlgorithm:  fields.HashAlgorithm,
		issuerNameHash: fields.IssuerNameHash,
		issuerKeyHash:  fields.IssuerKeyHash,
		serialNumber:   fields.SerialNumber,
		responderURL:   fields.ResponderURL,
		customData:     copyPointer(fields.CustomData),
	}, nil
}

// HashAlgorithm returns hashAlgorithm (section 2.36).
func (o OCSPRequestDataType) HashAlgorithm() HashAlgorithmEnumType {
	return o.hashAlgorithm
}

// IssuerNameHash returns issuerNameHash (section 2.36).
func (o OCSPRequestDataType) IssuerNameHash() IdentifierString128 {
	return o.issuerNameHash
}

// IssuerKeyHash returns issuerKeyHash (section 2.36).
func (o OCSPRequestDataType) IssuerKeyHash() String128 {
	return o.issuerKeyHash
}

// SerialNumber returns serialNumber (section 2.36).
func (o OCSPRequestDataType) SerialNumber() IdentifierString40 {
	return o.serialNumber
}

// ResponderURL returns responderURL (section 2.36).
func (o OCSPRequestDataType) ResponderURL() String512 {
	return o.responderURL
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (o OCSPRequestDataType) CustomData() *CustomDataType {
	return copyPointer(o.customData)
}

// String returns a text form of the [OCSPRequestDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	OCSPRequestDataType{hashAlgorithm: SHA256, issuerNameHash: 9f86d0,
//		issuerKeyHash: 60303a, serialNumber: 1A2B,
//		responderURL: http://ocsp.example}
//
// The format may change between releases; do not parse it.
func (o OCSPRequestDataType) String() string {
	text := newClassText("OCSPRequestDataType")
	text.add(hashAlgorithmField, o.hashAlgorithm.String())
	text.add("issuerNameHash", o.issuerNameHash.String())
	text.add("issuerKeyHash", o.issuerKeyHash.String())
	text.add("serialNumber", o.serialNumber.String())
	text.add("responderURL", o.responderURL.String())
	addOptional(text, "customData", o.customData)

	return text.String()
}
