//go:build bench

package benchmark

import (
	"strings"
	"testing"

	types "github.com/aasanchez/ocpp201types"
)

// Benchmarks are opt-in; run with `make test-bench`.

const (
	// string2500Length and identifierString128Length are the maximum
	// lengths of String2500 and IdentifierString128.
	string2500Length          = 2500
	identifierString128Length = 128
	integerSample             = 12345
	identifierSample          = "RFID-ABC1234567890"
	identifierSampleLower     = "rfid-abc1234567890"
	stringSample              = "Charging Station ñ €"
	decimalSample             = "-1234.567"
	sampleTimestamp           = "2025-01-02T15:00:00.123Z"
	sampleOffsetTimestamp     = "2025-01-02T17:00:00+02:00"
)

func BenchmarkNewString50(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewString50(stringSample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewString2500_MaxLength(b *testing.B) {
	b.ReportAllocs()

	long := strings.Repeat("ñ", string2500Length)

	for b.Loop() {
		_, err := types.NewString2500(long)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewString50_InvalidUTF8(b *testing.B) {
	b.ReportAllocs()

	const sample = "bad\xffvalue"

	for b.Loop() {
		_, _ = types.NewString50(sample)
	}
}

func BenchmarkNewIdentifierString36(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewIdentifierString36(identifierSample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewIdentifierString128_MaxLength(b *testing.B) {
	b.ReportAllocs()

	long := strings.Repeat("A", identifierString128Length)

	for b.Loop() {
		_, err := types.NewIdentifierString128(long)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewIdentifierString36_InvalidChar(b *testing.B) {
	b.ReportAllocs()

	const sample = "has space"

	for b.Loop() {
		_, _ = types.NewIdentifierString36(sample)
	}
}

func BenchmarkIdentifierString36Equal(b *testing.B) {
	b.ReportAllocs()

	left := mustIdentifier(b, identifierSample)
	right := mustIdentifier(b, identifierSampleLower)

	for b.Loop() {
		if !left.Equal(right) {
			b.Fatal("Equal = false, want true")
		}
	}
}

func BenchmarkNewInteger(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewInteger(integerSample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkIntegerString(b *testing.B) {
	b.ReportAllocs()

	integer := mustInteger(b, integerSample)

	for b.Loop() {
		_ = integer.String()
	}
}

func BenchmarkNewDecimal(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewDecimal(decimalSample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecimalFloat64(b *testing.B) {
	b.ReportAllocs()

	decimal := mustDecimal(b, decimalSample)

	for b.Loop() {
		_, err := decimal.Float64()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewDateTime(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewDateTime(sampleTimestamp)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewDateTime_Offset(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := types.NewDateTime(sampleOffsetTimestamp)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDateTimeString(b *testing.B) {
	b.ReportAllocs()

	dateTime := mustDateTime(b)

	for b.Loop() {
		_ = dateTime.String()
	}
}

func BenchmarkParseMeasurandEnumType(b *testing.B) {
	b.ReportAllocs()

	const sample = "Energy.Active.Import.Register"

	for b.Loop() {
		_, err := types.ParseMeasurandEnumType(sample)
		if err != nil {
			b.Fatal(err)
		}
	}
}
