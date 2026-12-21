//go:build !functional && !integration

package ocpp201types

import "testing"

const (
	// testHash is a hash of the tests.
	testHash = "9f86d0"
	// testSerial is a certificate serial number of the tests.
	testSerial = "1A2B"
	// testHashDataText is the text form of testHashData(t, SHA256).
	testHashDataText = "CertificateHashDataType{hashAlgorithm: SHA256, " +
		"issuerNameHash: 9f86d0, issuerKeyHash: 9f86d0, serialNumber: 1A2B}"
)

// testHashData returns a CertificateHashDataType with algorithm.
func testHashData(
	t *testing.T,
	algorithm HashAlgorithmEnumType,
) CertificateHashDataTypeFields {
	t.Helper()

	return CertificateHashDataTypeFields{
		HashAlgorithm: algorithm,
		IssuerNameHash: must[IdentifierString128](t)(
			NewIdentifierString128(testHash),
		),
		IssuerKeyHash: must[String128](t)(NewString128(testHash)),
		SerialNumber: must[IdentifierString40](t)(
			NewIdentifierString40(testSerial),
		),
		CustomData: nil,
	}
}

func TestNewCertificateHashDataType(t *testing.T) {
	t.Parallel()

	hashData := must[CertificateHashDataType](t)(NewCertificateHashDataType(
		testHashData(t, HashAlgorithmEnumTypeSHA256),
	))
	if hashData.HashAlgorithm() != HashAlgorithmEnumTypeSHA256 ||
		hashData.IssuerNameHash().Value() != testHash ||
		hashData.IssuerKeyHash().Value() != testHash ||
		hashData.SerialNumber().Value() != testSerial ||
		hashData.CustomData() != nil {
		t.Errorf(errAccessorsFmt, hashData)
	}

	wantString(t, hashData.String(), testHashDataText)

	_, err := NewCertificateHashDataType(testHashData(t, ""))
	requireFieldErrors(t, err, ErrEmptyValue, hashAlgorithmField)

	_, err = NewCertificateHashDataType(testHashData(t, testUnknownValue))
	requireFieldErrors(t, err, ErrInvalidValue, hashAlgorithmField)
}

// ocspFields returns the fields of an OCSPRequestDataType with algorithm.
func ocspFields(
	t *testing.T,
	algorithm HashAlgorithmEnumType,
) OCSPRequestDataTypeFields {
	t.Helper()

	hashData := testHashData(t, algorithm)

	return OCSPRequestDataTypeFields{
		HashAlgorithm:  algorithm,
		IssuerNameHash: hashData.IssuerNameHash,
		IssuerKeyHash:  hashData.IssuerKeyHash,
		SerialNumber:   hashData.SerialNumber,
		ResponderURL: must[String512](t)(
			NewString512("http://ocsp.example"),
		),
		CustomData: nil,
	}
}

func TestNewOCSPRequestDataType(t *testing.T) {
	t.Parallel()

	request := must[OCSPRequestDataType](t)(NewOCSPRequestDataType(
		ocspFields(t, HashAlgorithmEnumTypeSHA384),
	))
	if request.HashAlgorithm() != HashAlgorithmEnumTypeSHA384 ||
		request.IssuerNameHash().Value() != testHash ||
		request.IssuerKeyHash().Value() != testHash ||
		request.SerialNumber().Value() != testSerial ||
		request.ResponderURL().Value() != "http://ocsp.example" ||
		request.CustomData() != nil {
		t.Errorf(errAccessorsFmt, request)
	}

	wantString(t, request.String(),
		"OCSPRequestDataType{hashAlgorithm: SHA384, issuerNameHash: 9f86d0, "+
			"issuerKeyHash: 9f86d0, serialNumber: 1A2B, "+
			"responderURL: http://ocsp.example}")

	_, err := NewOCSPRequestDataType(ocspFields(t, ""))
	requireFieldErrors(t, err, ErrEmptyValue, hashAlgorithmField)

	_, err = NewOCSPRequestDataType(ocspFields(t, testUnknownValue))
	requireFieldErrors(t, err, ErrInvalidValue, hashAlgorithmField)
}

// chainFields returns the fields of a CertificateHashDataChainType with
// children.
func chainFields(
	t *testing.T,
	children []CertificateHashDataType,
) CertificateHashDataChainTypeFields {
	t.Helper()

	return CertificateHashDataChainTypeFields{
		CertificateType: GetCertificateIdUseEnumTypeV2GCertificateChain,
		CertificateHashData: must[CertificateHashDataType](t)(
			NewCertificateHashDataType(
				testHashData(t, HashAlgorithmEnumTypeSHA256),
			),
		),
		ChildCertificateHashData: children,
		CustomData:               nil,
	}
}

func TestNewCertificateHashDataChainType(t *testing.T) {
	t.Parallel()

	child := must[CertificateHashDataType](t)(NewCertificateHashDataType(
		testHashData(t, HashAlgorithmEnumTypeSHA512),
	))
	children := []CertificateHashDataType{child, child}

	chain := must[CertificateHashDataChainType](t)(
		NewCertificateHashDataChainType(chainFields(t, children)),
	)

	children[firstIndex] = CertificateHashDataType{}
	returned := chain.ChildCertificateHashData()
	returned[firstIndex] = CertificateHashDataType{}

	if chain.CertificateType() !=
		GetCertificateIdUseEnumTypeV2GCertificateChain ||
		chain.CertificateHashData().String() != testHashDataText ||
		len(chain.ChildCertificateHashData()) != twoItems ||
		chain.ChildCertificateHashData()[firstIndex].String() !=
			child.String() ||
		chain.CustomData() != nil {
		t.Errorf(errAccessorsFmt, chain)
	}

	wantString(t, chain.String(),
		"CertificateHashDataChainType{certificateType: V2GCertificateChain, "+
			"certificateHashData: "+testHashDataText+
			", childCertificateHashData: [2 items]}")

	empty := must[CertificateHashDataChainType](t)(
		NewCertificateHashDataChainType(
			chainFields(t, []CertificateHashDataType{}),
		),
	)
	if empty.ChildCertificateHashData() != nil {
		t.Errorf(ErrorMethodMismatch,
			"ChildCertificateHashData()", "[]", nil)
	}
}

func TestNewCertificateHashDataChainType_Empty(t *testing.T) {
	t.Parallel()

	fields := chainFields(t, []CertificateHashDataType{{}})
	fields.CertificateType = ""
	fields.CertificateHashData = CertificateHashDataType{}

	_, err := NewCertificateHashDataChainType(fields)
	requireFieldErrors(t, err, ErrEmptyValue,
		"certificateType",
		"certificateHashData.hashAlgorithm",
		"childCertificateHashData[0].hashAlgorithm")
}

func TestNewCertificateHashDataChainType_Invalid(t *testing.T) {
	t.Parallel()

	child := must[CertificateHashDataType](t)(NewCertificateHashDataType(
		testHashData(t, HashAlgorithmEnumTypeSHA256),
	))
	fields := chainFields(t, []CertificateHashDataType{
		child, child, child, child, child,
	})
	fields.CertificateType = testUnknownValue

	_, err := NewCertificateHashDataChainType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"certificateType", childCertificateHashDataField)

	requireValidationError(t, ValidationErrors(err)[secondIndex],
		ValidationError{
			Field:   childCertificateHashDataField,
			Type:    "CertificateHashDataType",
			Value:   "5 items",
			Rule:    childCertificateHashDataRule,
			Section: "Datatypes 2.5",
			Err:     ErrInvalidValue,
		})
}

// testIdTokenValue returns an IdTokenType of type ISO14443.
func testIdTokenValue(t *testing.T) IdTokenType {
	t.Helper()

	return must[IdTokenType](t)(NewIdTokenType(
		idTokenFields(t, testIdToken, IdTokenEnumTypeISO14443),
	))
}

func TestNewAuthorizationData(t *testing.T) {
	t.Parallel()

	info := must[IdTokenInfoType](t)(NewIdTokenInfoType(
		infoFields(AuthorizationStatusEnumTypeAccepted),
	))
	data := must[AuthorizationData](t)(NewAuthorizationData(
		AuthorizationDataFields{
			IdTokenInfo: &info,
			IdToken:     testIdTokenValue(t),
			CustomData:  nil,
		},
	))

	if data.IdTokenInfo() == nil ||
		data.IdToken().String() != testIdTokenValue(t).String() ||
		data.CustomData() != nil {
		t.Errorf(errAccessorsFmt, data)
	}

	wantString(t, data.String(),
		"AuthorizationData{idTokenInfo: IdTokenInfoType{status: Accepted}, "+
			"idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}}")
}

func TestNewAuthorizationData_Empty(t *testing.T) {
	t.Parallel()

	_, err := NewAuthorizationData(AuthorizationDataFields{
		IdTokenInfo: &IdTokenInfoType{},
		IdToken:     IdTokenType{},
		CustomData:  nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue,
		"idTokenInfo.status", "idToken.type")
}
