package ocpp201types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = VPNEnumType("")

// VPNEnumType is the OCPP 2.0.1 enumeration VPNEnumType: "Enumeration of VPN
// Types."
//
// Part 2 says that VPNEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.VPNType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.88 VPNEnumType.
type VPNEnumType string

// [VPNEnumType] values, as defined in OCPP 2.0.1 Edition 4, Part 2,
// Enumerations, section 3.88.
const (
	// VPNEnumTypeIKEv2 is "IKEv2": "IKEv2 VPN"
	VPNEnumTypeIKEv2 VPNEnumType = "IKEv2"
	// VPNEnumTypeIPSec is "IPSec": "IPSec VPN"
	VPNEnumTypeIPSec VPNEnumType = "IPSec"
	// VPNEnumTypeL2TP is "L2TP": "L2TP VPN"
	VPNEnumTypeL2TP VPNEnumType = "L2TP"
	// VPNEnumTypePPTP is "PPTP": "PPTP VPN"
	VPNEnumTypePPTP VPNEnumType = "PPTP"
)

// IsValid reports whether the value is one of the [VPNEnumType] values in
// OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.88.
func (v VPNEnumType) IsValid() bool {
	switch v {
	case VPNEnumTypeIKEv2,
		VPNEnumTypeIPSec,
		VPNEnumTypeL2TP,
		VPNEnumTypePPTP:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (v VPNEnumType) String() string {
	return string(v)
}

// ParseVPNEnumType returns the [VPNEnumType] whose value is exactly input, as
// spelled in OCPP 2.0.1 Edition 4, Part 2, Enumerations, section 3.88. The
// match is case-sensitive and input is not trimmed. For example,
// ParseVPNEnumType("IKEv2") returns VPNEnumTypeIKEv2, but
// ParseVPNEnumType("ikev2") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     VPNEnumType values of section 3.88.
func ParseVPNEnumType(
	input string,
) (VPNEnumType, error) {
	return parseEnum[VPNEnumType](
		input,
		"VPNEnumType",
		"Enumerations 3.88",
	)
}
