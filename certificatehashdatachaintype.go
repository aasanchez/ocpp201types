package ocpp201types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CertificateHashDataChainType)(nil)

const (
	// certificateHashDataChainSection is the section of Part 2 that defines
	// CertificateHashDataChainType.
	certificateHashDataChainSection = "Datatypes 2.5"
	// getCertificateIdUseSection is the section of
	// GetCertificateIdUseEnumType.
	getCertificateIdUseSection = "Enumerations 3.36"
	// getCertificateIdUseType is the spec name of
	// GetCertificateIdUseEnumType.
	getCertificateIdUseType = "GetCertificateIdUseEnumType"
	// certificateTypeRule is the description of certificateType in section
	// 2.5.
	certificateTypeRule = "Required. Indicates the type of the requested " +
		"certificate(s)."
	// childCertificateHashDataField is the spec name of the field
	// childCertificateHashData.
	childCertificateHashDataField = "childCertificateHashData"
	// childCertificateHashDataRule is the description of
	// childCertificateHashData in section 2.5, with its cardinality.
	childCertificateHashDataRule = "Optional. Information to identify the " +
		"child certificate(s). [cardinality 0..4]"
	// maxChildCertificates is the most items childCertificateHashData can
	// hold (cardinality 0..4).
	maxChildCertificates = 4
)

// CertificateHashDataChainTypeFields holds the validated fields of a
// [CertificateHashDataChainType] (section 2.5). Build each field with its
// own constructor; [NewCertificateHashDataChainType] checks them.
type CertificateHashDataChainTypeFields struct {
	// CertificateType is certificateType, [GetCertificateIdUseEnumType],
	// 1..1 (section 3.36). Spec: "Required. Indicates the type of the
	// requested certificate(s)."
	CertificateType GetCertificateIdUseEnumType
	// CertificateHashData is certificateHashData,
	// [CertificateHashDataType], 1..1 (section 2.6). Spec: "Required.
	// Information to identify a certificate."
	CertificateHashData CertificateHashDataType
	// ChildCertificateHashData is childCertificateHashData,
	// [CertificateHashDataType], 0..4 (section 2.6). Spec: "Optional.
	// Information to identify the child certificate(s)." Set it to nil to
	// leave the field absent; an empty list also leaves it absent.
	ChildCertificateHashData []CertificateHashDataType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CertificateHashDataChainType is the OCPP 2.0.1 class
// CertificateHashDataChainType. Section 2.5 gives it no description; it
// identifies an installed certificate and its child certificates.
//
// Fields: certificateType ([GetCertificateIdUseEnumType], 1..1),
// certificateHashData ([CertificateHashDataType], 1..1),
// childCertificateHashData ([CertificateHashDataType], 0..4) and
// customData ([CustomDataType], 0..1).
//
// The zero value CertificateHashDataChainType{} is not valid: it has no
// certificateType, and its certificateHashData has no hashAlgorithm.
//
// CertificateHashDataChainType holds a list (childCertificateHashData), so
// == does not compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Datatypes, section 2.5
// CertificateHashDataChainType.
type CertificateHashDataChainType struct {
	certificateType          GetCertificateIdUseEnumType
	certificateHashData      CertificateHashDataType
	childCertificateHashData []CertificateHashDataType
	customData               *CustomDataType
}

// NewCertificateHashDataChainType creates a new
// [CertificateHashDataChainType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - CertificateType is "Required" and is a [GetCertificateIdUseEnumType]
//     value (sections 2.5 and 3.36). An empty value wraps [ErrEmptyValue];
//     any other value wraps [ErrInvalidValue].
//   - CertificateHashData meets the rules of [CertificateHashDataType].
//     The zero value CertificateHashDataType{} does not. The Field of the
//     error is "certificateHashData.hashAlgorithm".
//   - ChildCertificateHashData has at most 4 items (section 2.5,
//     cardinality 0..4). More items wrap ErrInvalidValue.
//   - Each item of ChildCertificateHashData meets the rules of
//     CertificateHashDataType. The Field of each error starts with
//     "childCertificateHashData[i].".
//
// The JSON schema gives childCertificateHashData at least one item
// (minItems 1). An empty list means the field is absent, so
// NewCertificateHashDataChainType accepts it and stores no list.
func NewCertificateHashDataChainType(
	fields CertificateHashDataChainTypeFields,
) (CertificateHashDataChainType, error) {
	chain := CertificateHashDataChainType{
		certificateType:          fields.CertificateType,
		certificateHashData:      fields.CertificateHashData,
		childCertificateHashData: cloneList(fields.ChildCertificateHashData),
		customData:               copyPointer(fields.CustomData),
	}

	err := chain.validate()
	if err != nil {
		return CertificateHashDataChainType{}, err
	}

	return chain, nil
}

// CertificateType returns certificateType (section 2.5).
func (c CertificateHashDataChainType) CertificateType() GetCertificateIdUseEnumType {
	return c.certificateType
}

// CertificateHashData returns certificateHashData (section 2.5).
func (c CertificateHashDataChainType) CertificateHashData() CertificateHashDataType {
	return c.certificateHashData
}

// ChildCertificateHashData returns a copy of childCertificateHashData
// (section 2.5), or nil if the field is absent. A change to the returned
// slice does not change the [CertificateHashDataChainType].
func (c CertificateHashDataChainType) ChildCertificateHashData() []CertificateHashDataType {
	return slices.Clone(c.childCertificateHashData)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CertificateHashDataChainType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CertificateHashDataChainType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name, and a list only by its length. For example:
//
//	CertificateHashDataChainType{certificateType: V2GCertificateChain,
//		certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256,
//		issuerNameHash: 9f86d0, issuerKeyHash: 60303a, serialNumber: 1A2B},
//		childCertificateHashData: [2 items]}
//
// The format may change between releases; do not parse it.
func (c CertificateHashDataChainType) String() string {
	text := newClassText("CertificateHashDataChainType")
	text.add("certificateType", c.certificateType.String())
	text.add("certificateHashData", c.certificateHashData.String())
	text.list(childCertificateHashDataField, len(c.childCertificateHashData))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CertificateHashDataChainType] meets the
// rules of section 2.5 and of the sections of its fields. It returns nil
// for every value from [NewCertificateHashDataChainType]. validate never
// panics.
func (c CertificateHashDataChainType) validate() error {
	return errors.Join(
		requiredEnum(
			"certificateType",
			getCertificateIdUseType,
			c.certificateType,
			certificateTypeRule,
			certificateHashDataChainSection,
			getCertificateIdUseSection,
		),
		inField("certificateHashData", c.certificateHashData.validate()),
		maxItems(
			childCertificateHashDataField,
			"CertificateHashDataType",
			childCertificateHashDataRule,
			certificateHashDataChainSection,
			len(c.childCertificateHashData),
			maxChildCertificates,
		),
		classItems(childCertificateHashDataField, c.childCertificateHashData),
	)
}
