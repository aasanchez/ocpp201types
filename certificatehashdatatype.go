package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CertificateHashDataType)(nil)

const (
	// certificateHashDataSection is the section of Part 2 that defines
	// CertificateHashDataType.
	certificateHashDataSection = "Datatypes 2.6"
	// hashAlgorithmSection is the section of HashAlgorithmEnumType.
	hashAlgorithmSection = "Enumerations 3.42"
	// hashAlgorithmType is the spec name of HashAlgorithmEnumType.
	hashAlgorithmType = "HashAlgorithmEnumType"
	// hashAlgorithmField is the spec name of the field hashAlgorithm.
	hashAlgorithmField = "hashAlgorithm"
	// hashAlgorithmRule is the description of hashAlgorithm in sections 2.6
	// and 2.36.
	hashAlgorithmRule = "Required. Used algorithms for the hashes provided."
)

// CertificateHashDataTypeFields holds the validated fields of a
// [CertificateHashDataType] (section 2.6). Build each field with its own
// constructor; [NewCertificateHashDataType] checks them.
type CertificateHashDataTypeFields struct {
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
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CertificateHashDataType is the OCPP 2.0.1 class CertificateHashDataType.
// Section 2.6 gives it no description; it identifies a certificate by the
// hashes of its issuer and its serial number.
//
// Fields: hashAlgorithm ([HashAlgorithmEnumType], 1..1), issuerNameHash
// (identifierString[0..128], 1..1), issuerKeyHash (string[0..128], 1..1),
// serialNumber (identifierString[0..40], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value CertificateHashDataType{} is not valid: it has no
// hashAlgorithm.
//
// Not checked, because section 2.6 describes the values but states no rule
// for them: the hexadecimal form of the hashes, and the form of
// serialNumber ("without the prefix "0x" and without leading zeroes").
//
// Do not compare two CertificateHashDataType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.6
// CertificateHashDataType.
type CertificateHashDataType struct {
	hashAlgorithm  HashAlgorithmEnumType
	issuerNameHash IdentifierString128
	issuerKeyHash  String128
	serialNumber   IdentifierString40
	customData     *CustomDataType
}

// NewCertificateHashDataType creates a new [CertificateHashDataType] from
// validated fields.
//
// It returns a [*ValidationError] for the field "hashAlgorithm" if:
//   - HashAlgorithm is not a [HashAlgorithmEnumType] value (sections 2.6
//     and 3.42): "Required". An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
func NewCertificateHashDataType(
	fields CertificateHashDataTypeFields,
) (CertificateHashDataType, error) {
	hashData := CertificateHashDataType{
		hashAlgorithm:  fields.HashAlgorithm,
		issuerNameHash: fields.IssuerNameHash,
		issuerKeyHash:  fields.IssuerKeyHash,
		serialNumber:   fields.SerialNumber,
		customData:     copyPointer(fields.CustomData),
	}

	err := hashData.validate()
	if err != nil {
		return CertificateHashDataType{}, err
	}

	return hashData, nil
}

// HashAlgorithm returns hashAlgorithm (section 2.6).
func (c CertificateHashDataType) HashAlgorithm() HashAlgorithmEnumType {
	return c.hashAlgorithm
}

// IssuerNameHash returns issuerNameHash (section 2.6).
func (c CertificateHashDataType) IssuerNameHash() IdentifierString128 {
	return c.issuerNameHash
}

// IssuerKeyHash returns issuerKeyHash (section 2.6).
func (c CertificateHashDataType) IssuerKeyHash() String128 {
	return c.issuerKeyHash
}

// SerialNumber returns serialNumber (section 2.6).
func (c CertificateHashDataType) SerialNumber() IdentifierString40 {
	return c.serialNumber
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CertificateHashDataType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CertificateHashDataType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. For example:
//
//	CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: 9f86d0,
//		issuerKeyHash: 60303a, serialNumber: 1A2B}
//
// The format may change between releases; do not parse it.
func (c CertificateHashDataType) String() string {
	text := newClassText("CertificateHashDataType")
	text.add(hashAlgorithmField, c.hashAlgorithm.String())
	text.add("issuerNameHash", c.issuerNameHash.String())
	text.add("issuerKeyHash", c.issuerKeyHash.String())
	text.add("serialNumber", c.serialNumber.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CertificateHashDataType] meets the rules of
// sections 2.6 and 3.42. It returns nil for every value from
// [NewCertificateHashDataType]. For the zero value
// CertificateHashDataType{}, it returns the *ValidationError of
// hashAlgorithm, which wraps [ErrEmptyValue]. validate never panics.
func (c CertificateHashDataType) validate() error {
	return requiredEnum(
		hashAlgorithmField,
		hashAlgorithmType,
		c.hashAlgorithm,
		hashAlgorithmRule,
		certificateHashDataSection,
		hashAlgorithmSection,
	)
}
