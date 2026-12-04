package uno

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatTime(t *testing.T) {
	for _, test := range []struct {
		t        time.Time
		expected string
	}{
		{t: time.Date(2000, 1, 2, 3, 4, 5, 6, time.UTC), expected: "2000-01-02_03:04:05.000000006z"},
		{t: time.Date(2000, 1, 2, 3, 4, 5, 0, time.UTC), expected: "2000-01-02_03:04:05z"},
		{t: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTF+03:00", 3*60*60)), expected: "2000-01-02_03:04:05+h3"},
		{t: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTF-03:00", -3*60*60)), expected: "2000-01-02_03:04:05-h3"},
		{t: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTF+03:30", 3*60*60+30*60)), expected: "2000-01-02_03:04:05+h3n30"},
		{t: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTF-03:30", -3*60*60-30*60)), expected: "2000-01-02_03:04:05-h3n30"},
	} {
		assert.Equal(t, test.expected, formatTime(test.t))
	}
}

func TestParseTime(t *testing.T) {
	for _, test := range []struct {
		expected time.Time
		s        string
	}{
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 6, time.UTC), s: "2000-01-02_03:04:05.000000006z"},
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 0, time.UTC), s: "2000-01-02_03:04:05z"},
		{expected: time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC), s: "2000-01-02z"},
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC+03:00", 3*60*60)), s: "2000-01-02_03:04:05+h3"},
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC-03:00", -3*60*60)), s: "2000-01-02_03:04:05-h3"},
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC+03:30", 3*60*60+30*60)), s: "2000-01-02_03:04:05+h3n30"},
		{expected: time.Date(2000, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC-03:30", -3*60*60-30*60)), s: "2000-01-02_03:04:05-h3n30"},
		{expected: time.Date(0, 1, 1, 3, 4, 5, 6, time.Local), s: "03:04:05.000000006"},
	} {
		got, err := parseDateTime(test.s)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, got)
	}
}

func TestMarshalUnmarshalDuration(t *testing.T) {
	expected := -(time.Hour*12 + time.Minute*34 + time.Second*45 + time.Nanosecond*6)

	b, err := Marshal(expected)
	assert.NoError(t, err)

	var got time.Duration
	err = Unmarshal(b, &got)
	assert.NoError(t, err)

	assert.Equal(t, expected, got)
}
