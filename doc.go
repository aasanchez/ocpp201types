// Package ocpp201types implements the datatypes, the enumerations and the
// primitive datatypes of OCPP 2.0.1 Edition 4, Part 2 (Specification), with
// the errata sheet 2026-09, and the validation rules that the spec states
// for them.
//
// The package is in development. It holds the primitive datatypes, the
// errors, the core datatypes (identifiers, components, variables and
// status), the provisioning, device-model, security, transaction, metering
// and charging-needs datatypes and all 88 enumerations. The other
// datatypes arrive in the next pull requests.
//
// # Scope
//
// The package holds only the types of Part 2. Messages and the rules of
// their fields belong to a message library, and JSON encoding (Part 4,
// OCPP-J) belongs to a transport library. OCPP 2.1 belongs to a separate
// library.
//
// # Primitive datatypes
//
// Part 2, Generic, section 2.1.4 (Table 1) defines the primitive datatypes.
// The package has one type for each primitive and each length that the
// datatypes use:
//
//   - string[0..n]: [String8] to [String5500], one type per length, for
//     example [String20] for string[0..20]. Valid UTF-8, at most n
//     characters. A string is case-sensitive.
//   - identifierString[0..n]: [IdentifierString6] to
//     [IdentifierString128], for example [IdentifierString36] for the
//     idToken. Only a-z, A-Z, 0-9 and the characters *-_=:+|@. are allowed.
//     An identifierString is case-insensitive: compare two values with
//     Equal.
//   - integer: [Integer], a 32 bit signed number.
//   - decimal: [Decimal], an exact decimal number.
//   - dateTime: [DateTime], an RFC 3339 date and time with at most 3
//     decimal places (Generic, section 3.1), stored in UTC.
//
// The length of a string[0..n] and an identifierString[0..n] starts at 0,
// so an empty value is valid.
//
// # Datatypes and enumerations
//
// Each class of Part 2, Datatypes, is a struct type with the spec name, for
// example [IdTokenType]. It is built by one constructor that takes a
// <Class>Fields struct of validated values, for example [NewIdTokenType]
// and [IdTokenTypeFields], and checks the rules of its section. A class has
// one accessor per field, which returns a copy. A constructor that checks
// no rule cannot fail and returns no error. A boolean field is a Go bool,
// or a *bool when it is optional. The String method of a class hides the
// values of passwords, PINs and keys, for example in [APNType] and
// [VPNType].
//
// Each enumeration of Part 2, Enumerations, is a string type with typed
// constants, an IsValid method, a String method and a Parse<Type> function,
// for example [IdTokenEnumType], [IdTokenEnumTypeISO14443] and
// [ParseIdTokenEnumType]. Parse<Type> matches the spec spelling exactly.
//
// The zero value of a class with a required enumeration, such as
// IdTokenType{}, or with a stricter rule, such as EVSEType{} (id > 0), is
// not valid. A constructor that takes such a class as a field rejects its
// zero value, and the error names the path of the field, for example
// "groupIdToken.type".
//
// # Custom data
//
// Every class has an optional CustomData field of type [CustomDataType].
// It holds a vendorId and the other custom properties as JSON text, which
// the package keeps but does not read.
//
// # Errors
//
// A constructor returns a [*ValidationError] for each rule that the input
// breaks. It wraps [ErrEmptyValue] for an empty value that the spec does
// not allow, and [ErrInvalidValue] for any other broken rule. Its fields
// name the OCPP type, the rule in the words of the spec and the section.
// [ValidationErrors] returns every *ValidationError of an error. The error
// text gives the length of the rejected value, never the value itself.
//
// # Design
//
// Each class is built by one constructor, New<Class>(<Class>Fields), that
// checks the rules of its section and returns an immutable value. Each
// enumeration is a string type with typed constants, an IsValid method, a
// String method and a Parse<Type> function. A constructor reports each rule
// that the input breaks as an error; the package never panics, logs or
// exits.
//
// Every class has an optional CustomData field. Part 2 leaves customData out
// of its field tables, but "A CustomData element exists as an optional
// element in the JSON schemas of all types" (Part 2, DataTransfer, section
// 1).
//
// The package uses only the Go standard library.
package ocpp201types
