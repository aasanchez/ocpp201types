# Changelog

This file lists the changes in each release of `ocpp201types`. The version
numbers follow [Semantic Versioning](https://semver.org/). v1.0.0 is the
first release. The module path has no major-version suffix: it stays
`github.com/evcorehq/ocpp201types`.

Each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and build
and CI. Each line links the pull request that made the change.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names the
type or function, says what changed, cites the OCPP 2.0.1 Edition 4 section and
links the pull request.

## [Unreleased]

### Build System and CI

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- The Release workflow checks the tag signature against the GPG keys of
  the `aasanchez` account. It read the keys of the repository owner, the
  `evcorehq` organization, which has none, so the v1.2.0 run failed
  ([#25](https://github.com/evcorehq/ocpp201types/pull/25)).
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. Fuzz targets and benchmarks move from `tests_fuzz/` and
  `tests_benchmark/` to beside the code, without build tags, so plain
  `go test ./...` runs every fuzz seed. The schema conformance tests become
  functional tests and read the enumeration values from the package source.
  CI runs every level under `-race`, holds each package to 90% coverage and
  checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-coverage-html`, `lint-levels`.
  `make test-all` is gone; `scripts/release.sh` runs `make check test`.
  No API change.
  ([#24](https://github.com/evcorehq/ocpp201types/pull/24))

## [1.2.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. The API
does not change.

### ⚠ Module path change

- The module path is now `github.com/evcorehq/ocpp201types`. It was
  `github.com/aasanchez/ocpp201types`. To upgrade, replace the old path with the
  new one in your imports and run `go get
  github.com/evcorehq/ocpp201types@v1.2.0`. Versions up to v1.1.0 stay available
  at the old path. ([#23](https://github.com/evcorehq/ocpp201types/pull/23))

## [1.1.0] - 2026-12-19

Adds the four primitive string lengths that the messages of Part 2,
chapter 1 use, for ocpp201messages. No other change.

### Features

- `String64`, `String5600`, `String10000` and `IdentifierString32`: the
  primitive lengths that the messages of Part 2, chapter 1 use and no
  datatype uses (Part 2, Generic, section 2.1.4). The messages library
  needs them for CustomerInformationRequest.customerIdentifier,
  Get15118EVCertificateRequest/Response.exiRequest/exiResponse,
  CertificateSignedRequest.certificateChain and the checksum of
  PublishFirmwareRequest and UnpublishFirmwareRequest
  ([#18](https://github.com/evcorehq/ocpp201types/pull/18)).

## [1.0.0] - 2026-12-02

The first stable release. It holds the primitive datatypes, all 54
datatypes and all 88 enumerations of OCPP 2.0.1 Edition 4, Part 2, with the
errata sheet 2026-09, and the rules that Part 2 states for them. Tests check
every type against the official JSON schemas of Part 3, and fuzz tests
check every constructor that reads text or a number.

### Features

- Firmware, diagnostics, display and monitoring datatypes of Part 2,
  Datatypes: `ClearMonitoringResultType` (2.15), `EventDataType` (2.22),
  `FirmwareType` (2.24), `LogParametersType` (2.29), `MessageInfoType`
  (2.31, `id` 0 or more), `MonitoringDataType` (2.34, at least one
  `variableMonitoring` item), `SetMonitoringDataType` (2.42),
  `SetMonitoringResultType` (2.43, `id` only when `status` is `Accepted`)
  and `VariableMonitoringType` (2.52). Each monitor checks `severity` 0 to
  9. With this change the package holds all 54 datatypes of Part 2
  ([#13](https://github.com/evcorehq/ocpp201types/pull/13)).
- Charging profile, schedule and tariff datatypes of Part 2, Datatypes:
  `ChargingProfileType` (2.10, `stackLevel` 0 or more, 1 to 3
  `chargingSchedule` items, more than one only for `TxProfile`),
  `ChargingSchedulePeriodType` (2.11, `limit` with at most one fraction
  digit, `phaseToUse` 1 to 3 and only with `numberPhases` 1),
  `ChargingScheduleType` (2.12, 1 to 1024 periods), `CompositeScheduleType`
  (2.18), `ConsumptionCostType` (2.19, 1 to 3 `cost` items), `CostType`
  (2.20, `amountMultiplier` -3 to 3), `RelativeTimeIntervalType` (2.37),
  `SalesTariffEntryType` (2.39, `ePriceLevel` 0 or more) and
  `SalesTariffType` (2.40, 1 to 1024 entries)
  ([#12](https://github.com/evcorehq/ocpp201types/pull/12)).
- Charging-needs and smart-charging datatypes of Part 2, Datatypes:
  `ACChargingParametersType` (2.1), `ChargingLimitType` (2.7),
  `ChargingNeedsType` (2.8), `ChargingProfileCriterionType` (2.9,
  `stackLevel` 0 or more, at most 4 `chargingLimitSource` items),
  `ClearChargingProfileType` (2.14) and `DCChargingParametersType` (2.21,
  `stateOfCharge`, `fullSoC` and `bulkSoC` from 0 to 100)
  ([#11](https://github.com/evcorehq/ocpp201types/pull/11)).
- Transaction and metering datatypes of Part 2, Datatypes:
  `MeterValueType` (2.32, at least one `sampledValue` item),
  `SampledValueType` (2.41), `SignedMeterValueType` (2.46),
  `TransactionType` (2.48) and `UnitOfMeasureType` (2.49, errata 2026-09
  item 2.17) ([#10](https://github.com/evcorehq/ocpp201types/pull/10)).
- Security datatypes of Part 2, Datatypes: `AuthorizationData` (2.4),
  `CertificateHashDataChainType` (2.5, at most 4
  `childCertificateHashData` items), `CertificateHashDataType` (2.6) and
  `OCSPRequestDataType` (2.36)
  ([#9](https://github.com/evcorehq/ocpp201types/pull/9)).
- Provisioning and device-model datatypes of Part 2, Datatypes: `APNType`
  (2.3), `ChargingStationType` (2.13), `ComponentVariableType` (2.17),
  `GetVariableDataType` (2.25), `GetVariableResultType` (2.26,
  `attributeValue` present when `Accepted`), `ModemType` (2.33),
  `NetworkConnectionProfileType` (2.35, no `SOAP`, 3.61),
  `ReportDataType` (2.38, 1 to 4 `variableAttribute` items),
  `SetVariableDataType` (2.44), `SetVariableResultType` (2.45),
  `VariableAttributeType` (2.50, `value` omitted only for `WriteOnly`),
  `VariableCharacteristicsType` (2.51, `valuesList` for the list data
  types) and `VPNType` (2.54). `String()` hides passwords, PINs and keys
  ([#8](https://github.com/evcorehq/ocpp201types/pull/8)).
- The other 85 enumerations of Part 2, Enumerations, sections 3.1 to 3.88,
  with `IsValid`, `String` and `Parse<Type>`. The values match the JSON
  schemas of Part 3. `OCPPTransportEnumType` (3.61) keeps `SOAP`, because
  section 3.61 and the schemas list it
  ([#7](https://github.com/evcorehq/ocpp201types/pull/7)).
- Core datatypes of Part 2, Datatypes: `AdditionalInfoType` (2.2),
  `ComponentType` (2.16), `EVSEType` (2.23, `id` > 0), `IdTokenInfoType`
  (2.27, `chargingPriority` -9 to 9, the `language2` rules),
  `IdTokenType` (2.28, empty `idToken` for `NoAuthorization`),
  `MessageContentType` (2.30, printable ASCII for `ASCII`),
  `StatusInfoType` (2.47) and `VariableType` (2.53)
  ([#6](https://github.com/evcorehq/ocpp201types/pull/6)).
- `CustomDataType` with `vendorId` and the custom properties as JSON text,
  and an optional `CustomData` field on every class (Part 2, DataTransfer,
  section 1) ([#6](https://github.com/evcorehq/ocpp201types/pull/6)).
- Enumerations `AuthorizationStatusEnumType` (3.3), `IdTokenEnumType`
  (3.43) and `MessageFormatEnumType` (3.51), with `IsValid`, `String` and
  `Parse<Type>` ([#6](https://github.com/evcorehq/ocpp201types/pull/6)).
- Primitive datatypes of Part 2, Generic, section 2.1.4: `String8` to
  `String5500` (string[0..n], valid UTF-8, at most n characters),
  `IdentifierString6` to `IdentifierString128` (identifierString[0..n], its
  character set, case-insensitive `Equal`), `Integer` (32 bit), `Decimal`
  and `DateTime` (RFC 3339 with at most 3 decimal places, Generic,
  section 3.1) ([#5](https://github.com/evcorehq/ocpp201types/pull/5)).
- `ValidationError`, `ValidationErrors`, `ErrEmptyValue` and
  `ErrInvalidValue`. `Section` names the part of Part 2, for example
  "Generic 2.1.4" ([#5](https://github.com/evcorehq/ocpp201types/pull/5)).

### Build System and CI

- Go module `github.com/evcorehq/ocpp201types` (Go 1.26), and the lint
  config shared with the OCPP 1.6 libraries
  ([#3](https://github.com/evcorehq/ocpp201types/pull/3)).
- CI, Weekly, Weekly Security, Dependency Review, Go Report Card and Release
  workflows, release scripts and Makefile, as in `ocpp16types`. The test
  steps set `pipefail`, so a failing test fails the job
  ([#1](https://github.com/evcorehq/ocpp201types/pull/1)).

### Tests

- Schema conformance tests check every enumeration and every class against
  the 128 official JSON schemas of Part 3 (2020-03-31), copied into
  `testdata/schemas/`: the enumeration values, the field names, the Go type
  of each field, optional fields as pointers, and the cardinality and bounds
  that each field godoc states
  ([#14](https://github.com/evcorehq/ocpp201types/pull/14)).

- Fuzz tests (`tests_fuzz`, build tag `fuzz`) for every string and
  identifierString type, `Equal`, `NewInteger`, `NewDecimal`,
  `NewDateTime`, the 88 `Parse<Type>` functions and the rules of
  `ChargingSchedulePeriodType`, `VariableMonitoringType` and
  `DCChargingParametersType`; benchmarks (`tests_benchmark`, build tag
  `bench`) of the primitives and the largest classes
  ([#15](https://github.com/evcorehq/ocpp201types/pull/15)).

### Documentation

- AGENTS.md: when the spec is not conclusive, follow EVerest and cite it
  ([#6](https://github.com/evcorehq/ocpp201types/pull/6)).
- README, AGENTS.md, CONTRIBUTING.md, CLA.md, CODE_OF_CONDUCT.md, this
  changelog and the package overview in doc.go
  ([#4](https://github.com/evcorehq/ocpp201types/pull/4)).

[Unreleased]: https://github.com/evcorehq/ocpp201types/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/evcorehq/ocpp201types/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/evcorehq/ocpp201types/releases/tag/v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp201types/releases/tag/v1.0.0
