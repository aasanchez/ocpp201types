package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AuthorizationStatusEnumType("")

// AuthorizationStatusEnumType is the OCPP 2.0.1 enumeration
// AuthorizationStatusEnumType: "Status of an authorization response."
//
// AuthorizationStatusEnumType is used by the status field of
// [IdTokenInfoType] (section 2.27).
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.3
// AuthorizationStatusEnumType.
type AuthorizationStatusEnumType string

// [AuthorizationStatusEnumType] values, as defined in OCPP 2.0.1 Edition 4,
// Part 2, Enumerations, section 3.3.
const (
	// AuthorizationStatusEnumTypeAccepted is "Accepted": "Identifier is
	// allowed for charging."
	AuthorizationStatusEnumTypeAccepted AuthorizationStatusEnumType = "Accepted"
	// AuthorizationStatusEnumTypeBlocked is "Blocked": "Identifier has been
	// blocked. Not allowed for charging."
	AuthorizationStatusEnumTypeBlocked AuthorizationStatusEnumType = "Blocked"
	// AuthorizationStatusEnumTypeConcurrentTx is "ConcurrentTx": "Identifier
	// is already involved in another transaction and multiple transactions
	// are not allowed. (Only relevant for the response to a
	// transactionEventRequest(eventType=Started).)"
	AuthorizationStatusEnumTypeConcurrentTx AuthorizationStatusEnumType = "ConcurrentTx"
	// AuthorizationStatusEnumTypeExpired is "Expired": "Identifier has
	// expired. Not allowed for charging."
	AuthorizationStatusEnumTypeExpired AuthorizationStatusEnumType = "Expired"
	// AuthorizationStatusEnumTypeInvalid is "Invalid": "Identifier is
	// invalid. Not allowed for charging."
	AuthorizationStatusEnumTypeInvalid AuthorizationStatusEnumType = "Invalid"
	// AuthorizationStatusEnumTypeNoCredit is "NoCredit": "Identifier is
	// valid, but EV Driver doesn’t have enough credit to start charging. Not
	// allowed for charging."
	AuthorizationStatusEnumTypeNoCredit AuthorizationStatusEnumType = "NoCredit"
	// AuthorizationStatusEnumTypeNotAllowedTypeEVSE is "NotAllowedTypeEVSE":
	// "Identifier is valid, but not allowed to charge at this type of EVSE."
	AuthorizationStatusEnumTypeNotAllowedTypeEVSE AuthorizationStatusEnumType = "NotAllowedTypeEVSE"
	// AuthorizationStatusEnumTypeNotAtThisLocation is "NotAtThisLocation":
	// "Identifier is valid, but not allowed to charge at this location."
	AuthorizationStatusEnumTypeNotAtThisLocation AuthorizationStatusEnumType = "NotAtThisLocation"
	// AuthorizationStatusEnumTypeNotAtThisTime is "NotAtThisTime":
	// "Identifier is valid, but not allowed to charge at this location at
	// this time."
	AuthorizationStatusEnumTypeNotAtThisTime AuthorizationStatusEnumType = "NotAtThisTime"
	// AuthorizationStatusEnumTypeUnknown is "Unknown": "Identifier is
	// unknown. Not allowed for charging."
	AuthorizationStatusEnumTypeUnknown AuthorizationStatusEnumType = "Unknown"
)

// IsValid reports whether the value is one of the
// [AuthorizationStatusEnumType] values in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.3.
func (a AuthorizationStatusEnumType) IsValid() bool {
	switch a {
	case AuthorizationStatusEnumTypeAccepted,
		AuthorizationStatusEnumTypeBlocked,
		AuthorizationStatusEnumTypeConcurrentTx,
		AuthorizationStatusEnumTypeExpired,
		AuthorizationStatusEnumTypeInvalid,
		AuthorizationStatusEnumTypeNoCredit,
		AuthorizationStatusEnumTypeNotAllowedTypeEVSE,
		AuthorizationStatusEnumTypeNotAtThisLocation,
		AuthorizationStatusEnumTypeNotAtThisTime,
		AuthorizationStatusEnumTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AuthorizationStatusEnumType) String() string {
	return string(a)
}

// ParseAuthorizationStatusEnumType returns the [AuthorizationStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.3. The match is case-sensitive and input is not
// trimmed. For example, ParseAuthorizationStatusEnumType("Accepted") returns
// AuthorizationStatusEnumTypeAccepted, but
// ParseAuthorizationStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AuthorizationStatusEnumType values of section 3.3.
func ParseAuthorizationStatusEnumType(
	input string,
) (AuthorizationStatusEnumType, error) {
	return parseEnum[AuthorizationStatusEnumType](
		input,
		"AuthorizationStatusEnumType",
		"Enumerations 3.3",
	)
}
