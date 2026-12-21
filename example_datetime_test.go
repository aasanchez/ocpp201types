//go:build !functional && !integration

package ocpp201types_test

import (
	"errors"
	"fmt"
	"time"

	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewDateTime_fromTime builds a DateTime from a time.Time, such as
// time.Now(). Format the time in UTC first, with at most 3 decimal places:
// section 3.1 allows no more. time.RFC3339Nano can write 9.
func ExampleNewDateTime_fromTime() {
	// local stands for a time.Time of your application, such as
	// time.Now(), here in Paris (UTC+01:00).
	local, err := time.Parse(time.RFC3339, "2024-01-15T11:30:00.5+01:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	const milliseconds = "2006-01-02T15:04:05.000Z07:00"

	dateTime, err := types.NewDateTime(local.UTC().Format(milliseconds))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime)
	fmt.Println(dateTime.Value().Equal(local))
	// Output:
	// 2024-01-15T10:30:00.5Z
	// true
}

func ExampleNewDateTime() {
	dateTime, err := types.NewDateTime("2024-01-15T10:30:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2024-01-15T10:30:00Z
}

// ExampleNewDateTime_offset shows that a time zone offset is accepted
// (section 3.1) and the value is stored in UTC.
func ExampleNewDateTime_offset() {
	dateTime, err := types.NewDateTime("2024-01-15T15:30:00+05:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2024-01-15T10:30:00Z
}

// ExampleNewDateTime_invalid shows the error for a value that is not a
// date-time. The error names the rule and section 3.1, and gives the
// length of the input, not the input.
func ExampleNewDateTime_invalid() {
	_, err := types.NewDateTime("not-a-date")
	fmt.Println(err)
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// invalid value (10 bytes): all time values exchanged between CSMS and Charging Station SHALL be formatted as defined in RFC-3339 [the shape must be YYYY-MM-DDThh:mm:ss[.fraction] then Z or +hh:mm or -hh:mm] (dateTime, OCPP 2.0.1 Part 2 Generic 3.1)
	// true
}

// ExampleNewDateTime_strict shows that NewDateTime checks the exact
// RFC 3339 shape: every field has its full number of digits.
func ExampleNewDateTime_strict() {
	_, err := types.NewDateTime("2024-01-15T1:30:00Z")
	fmt.Println(err != nil)
	// Output:
	// true
}

// ExampleNewDateTime_tooManyDecimals shows that section 3.1 allows at most
// 3 decimal places.
func ExampleNewDateTime_tooManyDecimals() {
	_, err := types.NewDateTime("2024-01-15T10:30:00.1234Z")
	fmt.Println(err)
	// Output:
	// invalid value (25 bytes): the number of decimal places SHALL NOT exceed the maximum of 3 (dateTime, OCPP 2.0.1 Part 2 Generic 3.1)
}

// ExampleNewDateTime_lowerCase shows that the letters t and z can be lower
// case, as RFC 3339 section 5.6 allows. String writes them in upper case.
func ExampleNewDateTime_lowerCase() {
	dateTime, err := types.NewDateTime("2024-01-15t10:30:00z")
	fmt.Println(dateTime, err)
	// Output:
	// 2024-01-15T10:30:00Z <nil>
}

// ExampleNewDateTime_leapSecond shows that a leap second is rejected:
// time.Time cannot hold second 60, so this is a package limit.
func ExampleNewDateTime_leapSecond() {
	_, err := types.NewDateTime("2016-12-31T23:59:60Z")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// true
}

// ExampleNewDateTime_rangeOrPackageLimit shows how to tell a value that
// breaks section 3.1 from a value that only meets a package limit. Second
// 60 is a leap second only at 23:59 UTC; at 22:59 UTC it is out of range.
// A package limit has an empty Section.
func ExampleNewDateTime_rangeOrPackageLimit() {
	for _, input := range []string{
		"2016-12-31T23:59:60Z",      // a leap second: package limit
		"2016-12-31T23:59:60+01:00", // 22:59:60 UTC: out of range
	} {
		_, err := types.NewDateTime(input)

		verr, ok := errors.AsType[*types.ValidationError](err)
		if !ok {
			continue
		}

		fmt.Printf("%s section=%q\n", input, verr.Section)
	}
	// Output:
	// 2016-12-31T23:59:60Z section=""
	// 2016-12-31T23:59:60+01:00 section="Generic 3.1"
}
