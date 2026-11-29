package uno

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPairedValueString(t *testing.T) {
	expectedInt64 := PairedValue[int64]{Value: 100, Unit: "canadian dollar"}

	b, err := expectedInt64.MarshalUno()
	assert.NoError(t, err)
	assert.Equal(t, "100 canadian dollar", string(b))

	var gotInt64 PairedValue[int64]
	err = gotInt64.UnmarshalUno(b)
	assert.NoError(t, err)
	assert.Equal(t, expectedInt64, gotInt64)

	expectedFloat64 := PairedValue[float64]{Value: 100.12, Unit: "canadian dollar"}

	b, err = expectedFloat64.MarshalUno()
	assert.NoError(t, err)
	assert.Equal(t, "100.12 canadian dollar", string(b))

	var gotFloat64 PairedValue[float64]
	err = gotFloat64.UnmarshalUno(b)
	assert.NoError(t, err)
	assert.Equal(t, expectedFloat64, gotFloat64)
}

func TestPairedValue(t *testing.T) {
	type S struct {
		Key PairedValue[float64]
	}

	str := "Key= 100.12 canadian dollar\n"

	expected := S{
		Key: PairedValue[float64]{Value: 100.12, Unit: "canadian dollar"},
	}

	b, err := Marshal(expected)
	assert.NoError(t, err)
	assert.Equal(t, str, string(b))

	var got S
	err = Unmarshal([]byte(str), &got)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)
}
