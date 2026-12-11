package uno

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseDuration(t *testing.T) {
	s := "-y1q2m3w4d5_h6n7s8.000000009"

	expected := Duration{
		Negative:    true,
		Years:       1,
		Quarters:    2,
		Months:      3,
		Weeks:       4,
		Days:        5,
		Hours:       6,
		Minutes:     7,
		Seconds:     8,
		Nanoseconds: 9}

	got, err := ParseDuration(s)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)
}

func TestMarshalUnmarshalDuration(t *testing.T) {
	for _, test := range []struct {
		d Duration
		s string
	}{
		{d: Duration{
			Negative:    true,
			Years:       1,
			Quarters:    2,
			Months:      3,
			Weeks:       4,
			Days:        5,
			Hours:       6,
			Minutes:     7,
			Seconds:     8,
			Nanoseconds: 9}, s: "-y1q2m3w4d5_h6n7s8.000000009"},
		{d: Duration{
			Hours:       1,
			Minutes:     2,
			Seconds:     3,
			Nanoseconds: 4}, s: "h1n2s3.000000004"},
		{d: Duration{
			Years:    1,
			Quarters: 2,
			Months:   3,
			Weeks:    4,
			Days:     5,
		}, s: "y1q2m3w4d5"},
		{d: Duration{
			Nanoseconds: 1,
		}, s: "s0.000000001"},
	} {
		b, err := Marshal(test.d)
		assert.NoError(t, err)
		assert.Equal(t, test.s, string(b))

		var got Duration
		err = Unmarshal(b, &got)
		assert.NoError(t, err)
		assert.Equal(t, test.d, got)
	}
}

func TestDurationDuration(t *testing.T) {
	d := Duration{
		Negative:    true,
		Hours:       1,
		Minutes:     2,
		Seconds:     3,
		Nanoseconds: 4}

	got, err := d.Duration()
	assert.NoError(t, err)

	expected, err := time.ParseDuration("-1h2m3.000000004s")
	assert.NoError(t, err)

	assert.Equal(t, expected, got)
}

func TestRelativeDurationToDuration(t *testing.T) {
	var d time.Duration

	err := Unmarshal([]byte("y9999"), &d)
	assert.ErrorIs(t, err, ErrDurationIsRelative)
}

func TestGetDuration(t *testing.T) {
	for _, test := range []struct {
		d        time.Duration
		expected Duration
	}{
		{d: -time.Hour - 2*time.Minute - 3*time.Second - 4*time.Nanosecond, expected: Duration{Negative: true, Hours: 1, Minutes: 2, Seconds: 3, Nanoseconds: 4}},
	} {
		assert.Equal(t, test.expected, GetDuration(test.d))
	}
}
