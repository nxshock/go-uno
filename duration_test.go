package uno

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseDuration(t *testing.T) {
	s := "-y1q2m3w4d5_h6n7s8.000000009"

	expected := Duration{
		negative: true,
		y:        1,
		q:        2,
		m:        3,
		w:        4,
		d:        5,
		h:        6,
		n:        7,
		s:        8,
		ns:       9}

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
			negative: true,
			y:        1,
			q:        2,
			m:        3,
			w:        4,
			d:        5,
			h:        6,
			n:        7,
			s:        8,
			ns:       9}, s: "-y1q2m3w4d5_h6n7s8.000000009\n"}} {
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
		negative: true,
		h:        1,
		n:        2,
		s:        3,
		ns:       4}

	got, err := d.Duration()
	assert.NoError(t, err)

	expected, err := time.ParseDuration("-1h2m3.000000004s")
	assert.NoError(t, err)

	assert.Equal(t, expected, got)
}
