package uno

import (
	"fmt"
	"strconv"
	"strings"
)

type PairedValue[T int64 | float64] struct {
	Value T
	Unit  string
}

func (v *PairedValue[T]) MarshalUno() ([]byte, error) {
	return fmt.Appendf(nil, "%v %s", v.Value, v.Unit), nil
}

func (v *PairedValue[T]) UnmarshalUno(b []byte) (err error) {
	items := strings.SplitN(string(b), " ", 2)

	v.Unit = items[1]

	switch any(v.Value).(type) {
	case int64:
		i, err := strconv.ParseInt(items[0], 10, 64)
		if err != nil {
			return nil
		}
		v.Value = T(i)
	case float64:
		f, err := strconv.ParseFloat(items[0], 64)
		if err != nil {
			return nil
		}
		v.Value = T(f)
	}

	return nil
}
