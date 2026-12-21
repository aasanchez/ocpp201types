# ocpp201types

[![CI](https://github.com/evcorehq/ocpp201types/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp201types/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp201types.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp201types)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp201types)](https://goreportcard.com/report/github.com/evcorehq/ocpp201types)
[![codecov](https://codecov.io/gh/evcorehq/ocpp201types/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp201types)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp201types?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Strictly validated Go types for the datatypes and enumerations of the **Open
Charge Point Protocol (OCPP) 2.0.1** specification, Edition 4, Part 2, with
the errata sheet 2026-09. The types teach the spec: each one carries the
name, the rules and the section of the spec in its godoc.

> **Status:** Stable - v1.1.0. The module has the primitive datatypes, all
> 54 datatypes and all 88 enumerations of Part 2, checked against the
> official JSON schemas of Part 3. [CHANGELOG.md](CHANGELOG.md) lists each
> change.

## Overview

`ocpp201types` will hold the datatypes of OCPP 2.0.1 Part 2 and their rules,
such as `IdTokenType`, `ChargingProfileType` and `MeterValueType`, every
enumeration, such as `ConnectorStatusEnumType`, and the primitive datatypes,
such as `string[n]`, `identifierString`, `integer`, `decimal` and
`dateTime`. It holds nothing else.

Each library of this project follows one part of the spec. A rule belongs
only to the library of the part that states it:

| Library | Part of the spec |
|---|---|
| [`ocpp201types`](https://github.com/evcorehq/ocpp201types) | OCPP 2.0.1 Part 2: datatypes, enumerations and primitive datatypes |
| OCPP 2.0.1 message library (not yet started) | OCPP 2.0.1 Part 2: messages and the rules of their fields |
| OCPP-J 2.0.1 library (not yet started) | OCPP 2.0.1 Part 4: JSON encoding, schemas and `CALLERROR` |
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types), [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages), [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | OCPP 1.6 |

The spec source is the repository
[`aasanchez/ocpp.md`](https://github.com/aasanchez/ocpp.md): `OCPP201.md`
and the PDFs and JSON schemas in `spec.d/2.0.1/`. Where this library and the
spec disagree, the spec wins: open an issue.

The package has **zero external dependencies**: it uses only the Go standard
library.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp201types
```

Up to v1.1.0, the module path was `github.com/aasanchez/ocpp201types`. From
v1.2.0 it is `github.com/evcorehq/ocpp201types`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/). v1.0.0
is the first stable release. The module path has no major-version
suffix: it stays `github.com/evcorehq/ocpp201types`.

## Usage

The examples import the package with the `types` alias:

```go
import types "github.com/evcorehq/ocpp201types"
```

### Primitive datatypes

Each constructor checks the rules of Part 2, Generic, section 2.1.4, and
returns the value or an error:

```go
idToken, err := types.NewIdentifierString36("04A1B2C3")
if err != nil {
    return err
}

timestamp, err := types.NewDateTime("2024-01-15T10:30:00.123Z")
if err != nil {
    return err
}
```

An identifierString is case-insensitive. Compare two values with `Equal`,
not `==`:

```go
upper, _ := types.NewIdentifierString36("04A1B2C3")
lower, _ := types.NewIdentifierString36("04a1b2c3")
upper.Equal(lower) // true
```

### Datatypes

Each class has one constructor that takes a `<Class>Fields` struct of
validated values and checks the rules of its section:

```go
idToken, err := types.NewIdentifierString36("04A1B2C3")
if err != nil {
    return err
}

token, err := types.NewIdTokenType(types.IdTokenTypeFields{
    IdToken:        idToken,
    Type:           types.IdTokenEnumTypeISO14443,
    AdditionalInfo: nil,
    CustomData:     nil,
})
```

Enumerations have typed constants and a `Parse<Type>` function that
matches the spec spelling exactly:

```go
tokenType, err := types.ParseIdTokenEnumType("eMAID") // IdTokenEnumTypeEMAID
```

### Errors

Every validation failure is a `*ValidationError`. It wraps `ErrEmptyValue`
or `ErrInvalidValue`, and holds the OCPP type, the rejected value, the rule
in the words of the spec and the section:

```go
_, err := types.NewDateTime("2024-01-15T10:30:00.1234Z")
if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
    fmt.Println(validationErr.Rule)
    // The number of decimal places SHALL NOT exceed the maximum of 3.
    fmt.Println(validationErr.Section)
    // Generic 3.1
}
```

A constructor that checks several rules joins one `*ValidationError` for
each rule that fails. `types.ValidationErrors(err)` returns all of them. The
error text gives the length of the rejected value, never the value, so an
idToken does not reach the logs.

## Design Principles

The design is the one of `ocpp16types` v1.0.1:

- **Spec first.** Every rule cites its section of OCPP 2.0.1 Edition 4,
  Part 2. A rule that the spec text only implies is not checked.
- **One constructor per class.** `New<Class>(<Class>Fields)` takes validated
  values and returns an immutable value.
- **One pattern per kind of type.** Every enumeration has typed constants,
  `IsValid`, `String` and `Parse<Type>`. Every string length that the spec
  uses has its own named type.
- **Report, do not decide.** A constructor returns a `*ValidationError` that
  wraps `ErrEmptyValue` or `ErrInvalidValue`. The package never panics, logs
  or exits.
- **`customData` on every class.** Part 2 leaves it out of the field tables,
  but the JSON schemas allow it on every type (Part 2, DataTransfer, section 1),
  so every class has an optional `CustomData` field.
- **Minimal API.** The package exports only what the spec needs.

## Spec Coverage

### Primitive datatypes (Generic, section 2.1.4)

| Spec type | Go type | Rules checked |
|---|---|---|
| `string[0..n]` | `String8`, `String16`, `String20`, `String25`, `String32`, `String50`, `String64`, `String128`, `String255`, `String500`, `String512`, `String800`, `String1000`, `String2500`, `String5500`, `String5600`, `String10000` | Valid UTF-8; at most n characters |
| `identifierString[0..n]` | `IdentifierString6`, `IdentifierString20`, `IdentifierString32`, `IdentifierString36`, `IdentifierString40`, `IdentifierString50`, `IdentifierString128` | Only `a-z`, `A-Z`, `0-9`, `*-_=:+\|@.`; at most n characters; case-insensitive `Equal` |
| `integer` | `Integer` | 32 bit (31 bit resolution, 1 sign bit) |
| `decimal` | `Decimal` | Decimal notation; exact value |
| `dateTime` | `DateTime` | RFC 3339; at most 3 decimal places (Generic, section 3.1) |

The lengths are the ones that the datatypes and the messages of Part 2 use. `passwordString`,
`AnyType` and `boolean` get no type: no datatype uses them. The rule of
`decimal` on six decimal places applies only to messages sent to the
Charging Station, so the message library checks it. The text rules of
`integer` (no leading zeros, no plus sign) apply to the JSON text, so the
OCPP-J library checks them.

### Datatypes (Part 2, Datatypes)

| Spec type | Section | Rules checked besides the field types |
|---|---|---|
| `ACChargingParametersType` | 2.1 | None |
| `AdditionalInfoType` | 2.2 | None |
| `APNType` | 2.3 | `apnAuthentication` required |
| `AuthorizationData` | 2.4 | nested `idToken` and `idTokenInfo` valid |
| `CertificateHashDataChainType` | 2.5 | `certificateType` required; nested `certificateHashData` valid; at most 4 `childCertificateHashData` items, each valid |
| `CertificateHashDataType` | 2.6 | `hashAlgorithm` required |
| `ChargingLimitType` | 2.7 | `chargingLimitSource` required |
| `ChargingNeedsType` | 2.8 | `requestedEnergyTransfer` required |
| `ChargingProfileCriterionType` | 2.9 | `chargingProfilePurpose`, when set, in its enumeration; `stackLevel` >= 0; at most 4 `chargingLimitSource` items, each in its enumeration |
| `ChargingProfileType` | 2.10 | `stackLevel` >= 0; `chargingProfilePurpose` and `chargingProfileKind` required; `recurrencyKind`, when set, in its enumeration; 1 to 3 `chargingSchedule` items, each valid, more than one only for `TxProfile` |
| `ChargingSchedulePeriodType` | 2.11 | `limit` has at most one fraction digit; `phaseToUse` 1 to 3, and only with `numberPhases` 1 |
| `ChargingScheduleType` | 2.12 | `chargingRateUnit` required; `minChargingRate` has at most one fraction digit; 1 to 1024 `chargingSchedulePeriod` items; nested `salesTariff` valid |
| `ChargingStationType` | 2.13 | None |
| `ClearChargingProfileType` | 2.14 | `chargingProfilePurpose`, when set, in its enumeration |
| `ClearMonitoringResultType` | 2.15 | `status` required |
| `ComponentType` | 2.16 | `evse`, when set, is a valid `EVSEType` |
| `ComponentVariableType` | 2.17 | None |
| `CompositeScheduleType` | 2.18 | `chargingRateUnit` required; at least one `chargingSchedulePeriod` item |
| `ConsumptionCostType` | 2.19 | 1 to 3 `cost` items, each valid |
| `CostType` | 2.20 | `costKind` required; `amountMultiplier` -3 to 3 |
| `CustomDataType` | DataTransfer 1, Part 3 schema | None; custom properties are kept as JSON text |
| `DCChargingParametersType` | 2.21 | `stateOfCharge`, `fullSoC` and `bulkSoC` 0 to 100 |
| `EventDataType` | 2.22 | `trigger` and `eventNotificationType` required |
| `EVSEType` | 2.23 | `id` > 0 |
| `FirmwareType` | 2.24 | None |
| `GetVariableDataType` | 2.25 | `attributeType`, when set, in its enumeration |
| `GetVariableResultType` | 2.26 | `attributeStatus` required; `attributeValue` present when `attributeStatus` is `Accepted` |
| `IdTokenInfoType` | 2.27 | `status` required; `chargingPriority` -9 to 9; `language2` only with `language1` and different from it; nested `groupIdToken` and `personalMessage` valid |
| `IdTokenType` | 2.28 | `type` required; `idToken` empty when `type` is `NoAuthorization` (3.43) |
| `LogParametersType` | 2.29 | None |
| `MessageContentType` | 2.30 | `format` required; `content` printable ASCII when `format` is `ASCII` (3.51) |
| `MessageInfoType` | 2.31 | `id` >= 0; `priority` required; `state`, when set, in its enumeration; nested `message` valid |
| `MeterValueType` | 2.32 | at least one `sampledValue` item, each valid |
| `ModemType` | 2.33 | None |
| `MonitoringDataType` | 2.34 | at least one `variableMonitoring` item, each valid |
| `NetworkConnectionProfileType` | 2.35 | `ocppVersion`, `ocppTransport` and `ocppInterface` required; `ocppTransport` is not `SOAP` (3.61); nested `vpn` and `apn` valid |
| `OCSPRequestDataType` | 2.36 | `hashAlgorithm` required |
| `RelativeTimeIntervalType` | 2.37 | None |
| `ReportDataType` | 2.38 | `variableAttribute` has 1 to 4 items, each valid; nested `variableCharacteristics` valid |
| `SalesTariffEntryType` | 2.39 | `ePriceLevel` >= 0; at most 3 `consumptionCost` items, each valid |
| `SalesTariffType` | 2.40 | 1 to 1024 `salesTariffEntry` items |
| `SampledValueType` | 2.41 | `context`, `measurand`, `phase` and `location`, when set, in their enumerations |
| `SetMonitoringDataType` | 2.42 | `type` required; `severity` 0 to 9 |
| `SetMonitoringResultType` | 2.43 | `status` and `type` required; `severity` 0 to 9; `id` only when `status` is `Accepted` |
| `SetVariableDataType` | 2.44 | `attributeType`, when set, in its enumeration |
| `SetVariableResultType` | 2.45 | `attributeStatus` required; `attributeType`, when set, in its enumeration |
| `SignedMeterValueType` | 2.46 | None |
| `StatusInfoType` | 2.47 | None |
| `TransactionType` | 2.48 | `chargingState` and `stoppedReason`, when set, in their enumerations |
| `UnitOfMeasureType` | 2.49, errata 2.17 | None |
| `VariableAttributeType` | 2.50 | `value` present unless `mutability` is `WriteOnly` |
| `VariableCharacteristicsType` | 2.51 | `dataType` required; `valuesList` present when `dataType` is `OptionList`, `MemberList` or `SequenceList` |
| `VariableMonitoringType` | 2.52 | `type` required; `severity` 0 to 9 |
| `VariableType` | 2.53 | None |
| `VPNType` | 2.54 | `type` required |

Every class has an optional `CustomData` field. An empty optional list is
the same as an absent one: the JSON schemas give every optional list at
least one item.

Not checked, because the spec describes the value but states no rule a
type library can check: RFC 5646 language codes, the hexadecimal form of
ISO 14443 and ISO 15693 tokens, the content of `HTML` and `URI` messages,
the hexadecimal form of certificate hashes and serial numbers, the
Base64 form of signed meter values and firmware signatures, the PEM form of
certificates, the URI form of locations, and the units of measure (Wh, A, W).
A rule that depends on a configuration or device model variable is not
checked either, for example the limit `ChargingProfileEntries.maxLimit` on
the number of `chargingProfileId` items, or
`SmartChargingCtrlr.PeriodsPerSchedule`. Rules that only the functional
requirements of Part 2 state, for example on the order of schedule periods,
are not checked by this library. Rules
that depend on a message field are left to the message library, for
example "Required when UpdateType is Full" (`AuthorizationData`). Advice
such as "should" and "strongly advised" is not checked.

`OCPPTransportEnumType` accepts `SOAP`, because section 3.61 and the JSON
schemas list it. `NetworkConnectionProfileType` checks the sentence "SOAP is
currently not a valid value for OCPP 2.0".

`String()` hides the values of passwords, PINs and keys (`apnPassword`,
`simPin`, the `password` and `key` of `VPNType`), so that debugging output
does not leak them. The accessors return them.

### Enumerations (Part 2, Enumerations)

| Spec type | Section |
|---|---|
| `APNAuthenticationEnumType` | 3.1 |
| `AttributeEnumType` | 3.2 |
| `AuthorizationStatusEnumType` | 3.3 |
| `AuthorizeCertificateStatusEnumType` | 3.4 |
| `BootReasonEnumType` | 3.5 |
| `CancelReservationStatusEnumType` | 3.6 |
| `CertificateActionEnumType` | 3.7 |
| `CertificateSignedStatusEnumType` | 3.8 |
| `CertificateSigningUseEnumType` | 3.9 |
| `ChangeAvailabilityStatusEnumType` | 3.10 |
| `ChargingLimitSourceEnumType` | 3.11 |
| `ChargingProfileKindEnumType` | 3.12 |
| `ChargingProfilePurposeEnumType` | 3.13 |
| `ChargingProfileStatusEnumType` | 3.14 |
| `ChargingRateUnitEnumType` | 3.15 |
| `ChargingStateEnumType` | 3.16 |
| `ClearCacheStatusEnumType` | 3.17 |
| `ClearChargingProfileStatusEnumType` | 3.18 |
| `ClearMessageStatusEnumType` | 3.19 |
| `ClearMonitoringStatusEnumType` | 3.20 |
| `ComponentCriterionEnumType` | 3.21 |
| `ConnectorEnumType` | 3.22 |
| `ConnectorStatusEnumType` | 3.23 |
| `CostKindEnumType` | 3.24 |
| `CustomerInformationStatusEnumType` | 3.25 |
| `DataEnumType` | 3.26 |
| `DataTransferStatusEnumType` | 3.27 |
| `DeleteCertificateStatusEnumType` | 3.28 |
| `DisplayMessageStatusEnumType` | 3.29 |
| `EnergyTransferModeEnumType` | 3.30 |
| `EventNotificationEnumType` | 3.31 |
| `EventTriggerEnumType` | 3.32 |
| `FirmwareStatusEnumType` | 3.33 |
| `GenericDeviceModelStatusEnumType` | 3.34 |
| `GenericStatusEnumType` | 3.35 |
| `GetCertificateIdUseEnumType` | 3.36 |
| `GetCertificateStatusEnumType` | 3.37 |
| `GetChargingProfileStatusEnumType` | 3.38 |
| `GetDisplayMessagesStatusEnumType` | 3.39 |
| `GetInstalledCertificateStatusEnumType` | 3.40 |
| `GetVariableStatusEnumType` | 3.41 |
| `HashAlgorithmEnumType` | 3.42 |
| `IdTokenEnumType` | 3.43 |
| `InstallCertificateStatusEnumType` | 3.44 |
| `InstallCertificateUseEnumType` | 3.45 |
| `Iso15118EVCertificateStatusEnumType` | 3.46 |
| `LocationEnumType` | 3.47 |
| `LogEnumType` | 3.48 |
| `LogStatusEnumType` | 3.49 |
| `MeasurandEnumType` | 3.50 |
| `MessageFormatEnumType` | 3.51 |
| `MessagePriorityEnumType` | 3.52 |
| `MessageStateEnumType` | 3.53 |
| `MessageTriggerEnumType` | 3.54 |
| `MonitorEnumType` | 3.55 |
| `MonitoringBaseEnumType` | 3.56 |
| `MonitoringCriterionEnumType` | 3.57 |
| `MutabilityEnumType` | 3.58 |
| `NotifyEVChargingNeedsStatusEnumType` | 3.59 |
| `OCPPInterfaceEnumType` | 3.60 |
| `OCPPTransportEnumType` | 3.61 |
| `OCPPVersionEnumType` | 3.62 |
| `OperationalStatusEnumType` | 3.63 |
| `PhaseEnumType` | 3.64 |
| `PublishFirmwareStatusEnumType` | 3.65 |
| `ReadingContextEnumType` | 3.66 |
| `ReasonEnumType` | 3.67 |
| `RecurrencyKindEnumType` | 3.68 |
| `RegistrationStatusEnumType` | 3.69 |
| `ReportBaseEnumType` | 3.70 |
| `RequestStartStopStatusEnumType` | 3.71 |
| `ReservationUpdateStatusEnumType` | 3.72 |
| `ReserveNowStatusEnumType` | 3.73 |
| `ResetEnumType` | 3.74 |
| `ResetStatusEnumType` | 3.75 |
| `SendLocalListStatusEnumType` | 3.76 |
| `SetMonitoringStatusEnumType` | 3.77 |
| `SetNetworkProfileStatusEnumType` | 3.78 |
| `SetVariableStatusEnumType` | 3.79 |
| `TransactionEventEnumType` | 3.80 |
| `TriggerMessageStatusEnumType` | 3.81 |
| `TriggerReasonEnumType` | 3.82 |
| `UnlockStatusEnumType` | 3.83 |
| `UnpublishFirmwareStatusEnumType` | 3.84 |
| `UpdateEnumType` | 3.85 |
| `UpdateFirmwareStatusEnumType` | 3.86 |
| `UploadLogStatusEnumType` | 3.87 |
| `VPNEnumType` | 3.88 |

The table lists all 88 enumerations of section 3.

The other datatypes arrive in the next pull requests.

## Development

### Commands

The `Makefile` is the same in `ocpp16types`, `ocpp16messages`, `ocpp16j`
and `ocpp201types`.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, fuzz targets and benchmarks are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read source or `testdata`
  files from disk.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

The fuzz targets (`fuzz_*_test.go`) check each constructor that reads text
or a number against an independent rule: every `String<N>` (valid UTF-8, at
most N characters), every `IdentifierString<N>` (the identifierString
character set, at most N characters) and its case-insensitive `Equal`,
`NewInteger` (32-bit range), `NewDecimal` (decimal notation), `NewDateTime`
(RFC 3339 with at most 3 fraction digits) and every `Parse<Type>` function
of the 88 enumerations. Three class fuzzers check the rules of
`ChargingSchedulePeriodType` (`limit`, `phaseToUse`),
`VariableMonitoringType` (`severity`) and `DCChargingParametersType`
(state of charge). On an error, every constructor must return the zero
value and only `ErrEmptyValue` or `ErrInvalidValue`. The benchmarks
(`bench_*_test.go`) cover the primitive constructors, `Equal`, `String`, a
`Parse<Type>` function and the constructors of the largest classes.

The functional tests include schema conformance tests
(`schema_conformance_functional_test.go`). They read the 128 official JSON
schemas of OCPP 2.0.1 Part 3 (2020-03-31), copied unchanged into
`testdata/schemas/`, and check that:

- each definition says the same in every schema that holds it;
- the schemas and the package have the same 88 enumerations, with the same
  values;
- the schemas and the package have the same 55 classes (`CustomDataType`
  and the 54 datatypes), and each `<Class>Fields` struct has one field per
  property, with the Go type that the property needs (string length,
  integer, decimal, dateTime, boolean, enumeration, class or list), a
  pointer when the property is optional, and a godoc that states the
  cardinality (`minItems`, `maxItems`) and the bounds (`minimum`,
  `maximum`) of the schema.

The schemas do not tell a `string` from an `identifierString`; the test
takes that from the godoc of the field. It does not check `default`, which
tells a JSON reader what an absent field means: that belongs to the OCPP-J
library.

### CI

GitHub Actions runs these workflows. They are the same as in `ocpp16types`,
except for the module name.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and `stable`.
   Every test level once under the race detector, each package held to its
   coverage floor (`make test-coverage`); Codecov upload on `stable`. Codecov
   requires 100% coverage of the project and of each patch.
3. `golangci-lint` v2.15.0. It runs staticcheck.
4. `go vet`, then again with `GOARCH=386`, so the code also compiles where `int`
   has 32 bits. Then the test-levels check (`make lint-levels`).
5. Docs smoke: the example tests and markdownlint.
6. API diff: compares the exported API with the base commit, using `apidiff`. An
   incompatible change fails the job unless a commit declares it breaking
   (`type!:` or a `BREAKING CHANGE:` footer).
7. Required checks: passes only when every job above passes.

A new push to a pull request cancels the runs that are still in progress for
the older commit. Runs on `main` are never cancelled. Every action is pinned
to a commit SHA, and golangci-lint and apidiff are pinned to fixed versions.

### Project Structure

```text
ocpp201types/
├── *.go                  # One file per type (source + _test.go)
├── doc.go                # Package-level godoc
├── enum.go               # Shared Parse<Type> logic for enumerations
├── errors.go             # ValidationError and sentinel errors
├── testdata/schemas/     # Official OCPP 2.0.1 JSON schemas (Part 3)
├── docs/testing.md       # Testing policy
├── .github/workflows/    # CI configuration
├── scripts/              # CI helper scripts
├── Makefile              # Build, test, lint, format targets
├── golangci.yml          # Linter configuration
├── codecov.yml           # Coverage thresholds
├── CHANGELOG.md          # Changes in each release
├── CONTRIBUTING.md       # Contribution guidelines
├── CLA.md                # Contributor License Agreement
└── LICENSE               # MIT
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201types), or run a
local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp201types`.

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp201types/security). Do not open a
public issue for it.

The package checks every value when it is built, and its values are
immutable. It never panics, logs or exits: a constructor reports each rule
that the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
