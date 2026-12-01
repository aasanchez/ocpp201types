package ocpp201types

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DateTime)(nil)

const (
	// dateTimeType is the spec name of the datatype dateTime.
	dateTimeType = "dateTime"
	// dateTimeRule and dateTimeSection are the rule on dateTime values:
	// Generic, section 3.1 Time Format Requirements. Table 1 (section 2.1.4)
	// states the same rule.
	dateTimeRule = "All time values exchanged between CSMS and Charging " +
		"Station SHALL be formatted as defined in RFC-3339."
	dateTimeSection = "Generic 3.1"
	// fractionRule is the extra limit of section 3.1 on fractional seconds.
	fractionRule = "The number of decimal places SHALL NOT exceed the " +
		"maximum of 3."
	// minDateTimeYear and maxDateTimeYear are the years that an RFC 3339
	// timestamp can hold: the full-date has a four-digit year.
	minDateTimeYear = 0
	maxDateTimeYear = 9999
	// offsetLayout is an RFC 3339 numeric offset after its sign, where d is
	// a digit. offsetLength is the length of the offset with its sign.
	offsetLayout = "dd:dd"
	offsetLength = len(plusSign) + len(offsetLayout)
	// offsetHourStart, offsetHourEnd, offsetMinuteStart and offsetMinuteEnd
	// bound the hour and the minute in "+hh:mm".
	offsetHourStart   = 1
	offsetHourEnd     = 3
	offsetMinuteStart = 4
	offsetMinuteEnd   = 6
	// utcDesignator is the zone of a UTC date-time. RFC 3339 section 5.6
	// also allows the lower case "z".
	utcDesignator      = "Z"
	utcDesignatorLower = "z"
	// plusSign and minusSign start a numeric offset.
	plusSign  = "+"
	minusSign = "-"
	// fractionSeparator starts the fraction of a second.
	fractionSeparator = '.'
	// maxOffsetHour and maxOffsetMinute are the largest offset parts that
	// RFC 3339 allows (time-numoffset uses time-hour and time-minute).
	maxOffsetHour   = 23
	maxOffsetMinute = 59
	// dateTimeLayout is the fixed start of an RFC 3339 date-time, where d
	// is a digit. secondsEnd is its length.
	dateTimeLayout = "dddd-dd-ddTdd:dd:dd"
	secondsEnd     = len(dateTimeLayout)
	// dateSeparatorIndex is the index of the letter T between the date and
	// the time. timeStart is the index of the hour.
	dateSeparatorIndex = 10
	timeStart          = dateSeparatorIndex + 1
	// minDateTimeLength is the shortest RFC 3339 date-time, with "Z".
	minDateTimeLength = secondsEnd + 1
	// maxFractionDigits is the largest number of fraction digits that
	// section 3.1 allows.
	maxFractionDigits = 3
	// leapSecond is second 60, which ISO 8601 and RFC 3339 allow for a
	// leap second. time.Time cannot hold it.
	leapSecond = "60"
	// lastSecond replaces a leap second for the range check of time.Parse,
	// which rejects second 60.
	lastSecond = "59"
	// leapSecondHour and leapSecondMinute are the UTC hour and minute of a
	// leap second: 23:59:60 UTC (RFC 3339 section 5.7).
	leapSecondHour   = 23
	leapSecondMinute = 59
)

// DateTime is the OCPP 2.0.1 primitive datatype dateTime: a point in time
// written as defined in RFC 3339.
//
// Section 3.1 (Time Format Requirements, normative) says: "All time values
// exchanged between CSMS and Charging Station SHALL be formatted as defined
// in RFC-3339. Additionally fractional seconds have been given an extra
// limit. The number of decimal places SHALL NOT exceed the maximum of 3.
// However, it is RECOMMENDED to omit fractional seconds entirely". It also
// says: "It is strongly RECOMMENDED to exchange all time values between
// CSMS and Charging Station as UTC, with the time zone designator 'Z'".
//
// DateTime therefore accepts any time zone offset and stores the value in
// UTC. The point in time does not change; only the original offset is not
// kept. String always returns the UTC form, with the designator Z.
//
// Two DateTime values are equal with == when they hold the same point in
// time, because DateTime stores every value in UTC. For example,
// "2024-01-15T15:30:00+05:00" and "2024-01-15T10:30:00Z" are ==.
//
// The zero value DateTime{} is a valid value: 0001-01-01T00:00:00Z, the
// zero value of [time.Time]. A required dateTime field that is not set
// therefore holds that point in time and passes validation.
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Generic, section 2.1.4 Primitive
// Datatypes and section 3.1 Time Format Requirements.
type DateTime struct {
	value time.Time
}

// NewDateTime creates a [DateTime] from an RFC 3339 date-time (section
// 3.1). It accepts any time zone offset and a fraction of a second of at
// most 3 digits.
//
// To build a DateTime from a [time.Time], such as time.Now(), format it in
// UTC first, with at most 3 fraction digits:
//
//	dateTime, err := ocpp201types.NewDateTime(
//		t.UTC().Format("2006-01-02T15:04:05.999Z07:00"),
//	)
//
// Call UTC before Format, so that the offset is Z. The layout cuts the
// fraction to 3 digits and leaves out a zero fraction. The error is not
// nil only when t is outside the years 0000 to 9999 in UTC.
//
// value must have exactly this shape:
//
//	YYYY-MM-DDThh:mm:ss[.fraction](Z|+hh:mm|-hh:mm)
//
// Every field has its full number of digits ("T1:30:00" is rejected), and
// the fraction uses a dot and has 1 to 3 digits. The letters T and Z can
// also be lower case, as RFC 3339 section 5.6 allows; String always writes
// them in upper case. Examples: "2024-01-15T10:30:00Z",
// "2024-01-15T10:30:00.123Z", "2024-01-15T15:30:00+05:00" and
// "2024-01-15t10:30:00z".
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if value is empty (section 3.1).
//   - [ErrInvalidValue] if value does not have the shape above, if a field
//     is out of range (for example month 13, February 30, hour 24 or an
//     offset outside -23:59 to +23:59), or if second 60 is not at 23:59 UTC
//     (section 3.1, RFC 3339).
//   - ErrInvalidValue if the fraction has more than 3 digits, even when the
//     extra digits are zeros (section 3.1).
//   - ErrInvalidValue for a leap second (second 60 at 23:59 UTC, as in
//     "2016-12-31T23:59:60Z"). RFC 3339 allows it, but time.Time cannot
//     hold it. This is a package limit: the error has no spec section.
//   - ErrInvalidValue if the value in UTC falls outside the years 0000 to
//     9999, as "0000-01-01T00:00:00+01:00" (year -1 in UTC) does. RFC 3339
//     allows it, but DateTime stores the value in UTC and String writes a
//     year of four digits. This is a package limit: the error has no spec
//     section.
//
// NewDateTime checks the shape first: a value without the shape gets only
// that error. It then checks the offset, the fraction and the range of the
// fields, and reports every one of them that fails, joined (see
// [ValidationErrors]). The range is checked only when the offset is valid.
// The two package limits come last, so a value with a field out of range,
// such as "2024-02-30T23:59:60Z", always gets the range error.
func NewDateTime(value string) (DateTime, error) {
	if value == "" {
		return DateTime{}, emptyValue(
			"",
			dateTimeType,
			dateTimeRule,
			dateTimeSection,
		)
	}

	if !hasDateTimeShape(value) {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			value,
			dateTimeRule+" [the shape must be "+
				"YYYY-MM-DDThh:mm:ss[.fraction] then Z or +hh:mm or -hh:mm]",
			dateTimeSection,
		)
	}

	parts := splitDateTime(value)

	timestamp, err := checkDateTimeRules(value, parts)
	if err != nil {
		return DateTime{}, err
	}

	err = checkPackageLimits(value, parts, timestamp.UTC())
	if err != nil {
		return DateTime{}, err
	}

	return newDateTimeUTC(value, timestamp.UTC())
}

// checkPackageLimits checks a leap second, which RFC 3339 allows but
// [time.Time] cannot hold. It runs after the range check, so it sees only
// values whose fields are in range. utc is the value in UTC, with a leap
// second read as second 59.
func checkPackageLimits(
	input string,
	parts dateTimeParts,
	utc time.Time,
) error {
	if parts.leapSecond {
		// RFC 3339 section 5.7 allows second 60 only for a leap second,
		// which happens at 23:59:60 UTC.
		if utc.Hour() != leapSecondHour || utc.Minute() != leapSecondMinute {
			return invalidValue(
				"",
				dateTimeType,
				input,
				dateTimeRule+" [second 60 is a leap second, which "+
					"happens only at 23:59:60 UTC]",
				dateTimeSection,
			)
		}

		return invalidValue(
			"",
			dateTimeType,
			input,
			"package limit: time.Time cannot hold a leap second "+
				"(second 60)",
			"",
		)
	}

	return nil
}

// newDateTimeUTC checks the year of a UTC value and returns the [DateTime].
// input is the value that the caller gave, for the error. The year check is
// a package limit, not a rule of RFC 3339: "0000-01-01T00:00:00+01:00" is a
// valid RFC 3339 value, but its year in UTC is -1, which String cannot
// write.
func newDateTimeUTC(input string, utc time.Time) (DateTime, error) {
	if year := utc.Year(); year < minDateTimeYear || year > maxDateTimeYear {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			fmt.Sprintf(
				"package limit: DateTime stores the value in UTC, and "+
					"String writes an RFC 3339 year of four digits, so "+
					"the year in UTC must be %04d to %04d",
				minDateTimeYear,
				maxDateTimeYear,
			),
			"",
		)
	}

	return DateTime{value: utc}, nil
}

// dateTimeParts is the result of splitDateTime.
type dateTimeParts struct {
	// normalized is the input ready for time.Parse: a leap second is
	// written as second 59.
	normalized string
	// leapSecond reports whether the input has second 60.
	leapSecond bool
	// fraction is the fraction of a second of the input with its dot, or
	// "" when the input has none.
	fraction string
}

// checkDateTimeRules checks the rules of section 3.1 on a value with the
// RFC 3339 shape: the offset range, the number of fraction digits and the
// range of the date and time fields. It reports every rule that fails,
// joined. time.Parse checks the range of the fields, so it reads the value
// with the fraction cut to 3 digits; it runs only when the offset is valid,
// because time.Parse also rejects an invalid offset.
func checkDateTimeRules(
	input string,
	parts dateTimeParts,
) (time.Time, error) {
	offsetErr := validateOffset(input)

	errs := []error{offsetErr}

	if len(parts.fraction) > len(string(fractionSeparator))+maxFractionDigits {
		errs = append(errs, invalidValue(
			"",
			dateTimeType,
			input,
			fractionRule,
			dateTimeSection,
		))
	}

	var timestamp time.Time

	if offsetErr == nil {
		var parseErr error

		// time.Parse checks the range of every field first, so that a
		// value with a field out of range, such as
		// "2024-02-30T23:59:60Z", gets the range error, not a package
		// limit. time.Parse rejects second 60, so the check reads a leap
		// second as second 59.
		timestamp, parseErr = time.Parse(time.RFC3339Nano, parts.normalized)
		if parseErr != nil {
			errs = append(errs, invalidValue(
				"",
				dateTimeType,
				input,
				dateTimeRule+" [a date or time field is out of range]",
				dateTimeSection,
			))
		}
	}

	return timestamp, errors.Join(errs...)
}

// splitDateTime prepares input, which has the RFC 3339 shape (see
// hasDateTimeShape), for time.Parse: it writes the letters T and Z in upper
// case, a leap second as second 59 and at most 3 fraction digits.
// time.Parse accepts a one-digit hour and a comma before the fraction, so
// NewDateTime checks the shape first.
func splitDateTime(input string) dateTimeParts {
	var parts dateTimeParts

	// RFC 3339 section 5.6 allows a lower case "t" and "z". time.Parse
	// needs the upper case letters, and String writes them.
	head := input[:dateSeparatorIndex] + "T" +
		input[timeStart:secondsEnd]
	rest := input[secondsEnd:]

	if head[secondsEnd-len(leapSecond):] == leapSecond {
		parts.leapSecond = true
		head = head[:secondsEnd-len(leapSecond)] + lastSecond
	}

	zone := rest[strings.IndexAny(rest, "Zz+-"):]
	parts.fraction = strings.TrimSuffix(rest, zone)

	if zone == utcDesignatorLower {
		zone = utcDesignator
	}

	parts.normalized = head + parts.fraction[:min(
		len(parts.fraction),
		len(string(fractionSeparator))+maxFractionDigits,
	)] + zone

	return parts
}

// hasDateTimeShape reports whether input has the RFC 3339 date-time shape
// YYYY-MM-DDThh:mm:ss[.fraction](Z|+hh:mm|-hh:mm), with every digit in
// place. It does not check the range of the fields.
func hasDateTimeShape(input string) bool {
	if len(input) < minDateTimeLength {
		return false
	}

	// RFC 3339 section 5.6 allows a lower case "t".
	head := []byte(input[:secondsEnd])
	if head[dateSeparatorIndex] == 't' {
		head[dateSeparatorIndex] = 'T'
	}

	if !matchesLayout(string(head), dateTimeLayout) {
		return false
	}

	zone, ok := skipFraction(input[secondsEnd:])
	if !ok {
		return false
	}

	return isZone(zone)
}

// matchesLayout reports whether text has the length of layout and matches
// it byte by byte, where d in layout stands for an ASCII digit.
func matchesLayout(text, layout string) bool {
	if len(text) != len(layout) {
		return false
	}

	for index := range len(layout) {
		want, got := layout[index], text[index]
		if want == 'd' && !isDigit(got) || want != 'd' && got != want {
			return false
		}
	}

	return true
}

// skipFraction returns rest without its leading fraction of a second, a
// period and one or more digits. It reports false when rest has a period
// with no digit after it.
func skipFraction(rest string) (string, bool) {
	if !strings.HasPrefix(rest, string(fractionSeparator)) {
		return rest, true
	}

	fraction := rest[len("."):]
	remainder := strings.TrimLeft(fraction, "0123456789")

	return remainder, len(remainder) < len(fraction)
}

// isZone reports whether zone is "Z", "z" or a numeric offset with the
// shape +hh:mm or -hh:mm.
func isZone(zone string) bool {
	if zone == utcDesignator || zone == utcDesignatorLower {
		return true
	}

	if zone == "" {
		return false
	}

	sign, offset := zone[:len(plusSign)], zone[len(plusSign):]

	return (sign == plusSign || sign == minusSign) &&
		matchesLayout(offset, offsetLayout)
}

// isDigit reports whether b is an ASCII digit.
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// validateOffset checks the hour and minute of a numeric offset. The input
// must already have the RFC 3339 shape. [time.Parse] accepts offset hours up
// to 24 and offset minutes up to 99, but RFC 3339 allows 00-23 and 00-59.
func validateOffset(input string) error {
	if strings.HasSuffix(input, utcDesignator) ||
		strings.HasSuffix(input, utcDesignatorLower) {
		return nil
	}

	offset := input[len(input)-offsetLength:]

	hour, hourErr := strconv.Atoi(offset[offsetHourStart:offsetHourEnd])
	minute, minuteErr := strconv.Atoi(
		offset[offsetMinuteStart:offsetMinuteEnd],
	)

	if hourErr != nil || minuteErr != nil ||
		hour > maxOffsetHour || minute > maxOffsetMinute {
		return invalidValue(
			"",
			dateTimeType,
			input,
			dateTimeRule+" [the time zone offset must be -23:59 to "+
				"+23:59]",
			dateTimeSection,
		)
	}

	return nil
}

// Value returns the point in time as a [time.Time] in UTC.
func (d DateTime) Value() time.Time {
	return d.value
}

// String implements [fmt.Stringer]. It returns the value in UTC in RFC 3339
// notation, with the designator Z, and with fractional seconds only when
// they are not zero (section 3.1 recommends to omit them). A DateTime holds
// at most 3 fraction digits, so String never writes more than 3.
func (d DateTime) String() string {
	return d.value.Format(time.RFC3339Nano)
}
