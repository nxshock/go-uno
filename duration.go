package uno

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"time"
)

type Duration struct {
	negative bool
	y        uint64 // year
	q        uint64 // quarter
	m        uint64 // month
	w        uint64 // week
	d        uint64 // day
	h        uint64 // hour
	n        uint64 // minute
	s        uint64 // second
	ns       uint64 // nanosecond
}

func (d *Duration) String() string {
	buf := new(bytes.Buffer)

	if d.negative {
		buf.WriteString("-")
	}

	hasSep := false

	if d.y > 0 {
		fmt.Fprintf(buf, "y%d", d.y)
	}
	if d.q > 0 {
		fmt.Fprintf(buf, "q%d", d.q)
	}
	if d.m > 0 {
		fmt.Fprintf(buf, "m%d", d.m)
	}
	if d.w > 0 {
		fmt.Fprintf(buf, "w%d", d.w)
	}
	if d.d > 0 {
		fmt.Fprintf(buf, "d%d", d.d)
	}
	if d.h > 0 {
		if buf.Len() > 1 && !hasSep {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "h%d", d.h)
	}
	if d.n > 0 {
		if buf.Len() > 1 && !hasSep {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "n%d", d.n)
	}
	if d.s > 0 {
		if buf.Len() > 1 && !hasSep {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "s%d", d.s)
	}
	if d.ns > 0 {
		if d.s == 0 {
			fmt.Fprintf(buf, "s0.%09d", d.ns)
		} else {
			fmt.Fprintf(buf, ".%09d", d.ns)
		}
	}

	return buf.String()
}

func (d *Duration) MarshalUno() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *Duration) UnmarshalUno(s []byte) (err error) {
	if len(s) == 0 {
		return nil
	}

	if s[0] == '-' {
		d.negative = true
		s = s[1:]
	}

	if len(s) == 0 {
		return fmt.Errorf("only negative sign presented")
	}

	pieses := make([]string, 0)

	nsec := 0

loop:
	for len(s) > 0 {
		l := s[0]
		s = s[1:]
		switch {
		case slices.Contains([]byte{'y', 'q', 'm', 'w', 'd', 'h', 'n', 's'}, l):
			var tmp []byte
			for len(s) > 0 {
				if s[0] >= '0' && s[0] <= '9' {
					tmp = append(tmp, s[0])
					s = s[1:]
				} else {
					break
				}
			}
			if len(tmp) == 0 {
				return fmt.Errorf("wrong format")
			}
			pieses = append(pieses, string(append([]byte{l}, tmp...)))

			v, err := strconv.ParseUint(string(tmp), 10, 64)
			if err != nil {
				return fmt.Errorf("wrong format")
			}

			switch l {
			case 'y':
				d.y = v
			case 'q':
				d.q = v
			case 'm':
				d.m = v
			case 'w':
				d.w = v
			case 'd':
				d.d = v
			case 'h':
				d.h = v
			case 'n':
				d.n = v
			case 's':
				d.s = v
				if l == 's' && len(s) > 0 && s[0] == '.' {
					pos := 1
					for ; pos < len(s) && isDigit(s, pos); pos++ {
					}
					nsec, _, _ = parseNanoseconds(s, pos)
					d.ns = uint64(nsec)
					break loop
				}
			}
		case l == '_':
			continue
		default:
			return fmt.Errorf("unexpected char: %s", string(l))
		}
	}

	return nil
}

func (d *Duration) Duration() (time.Duration, error) {
	if d.y > 0 {
		return 0, fmt.Errorf("duration with year")
	}
	if d.q > 0 {
		return 0, fmt.Errorf("duration with quarters")
	}
	if d.m > 0 {
		return 0, fmt.Errorf("duration with months")
	}
	if d.w > 0 {
		return 0, fmt.Errorf("duration with weeks")
	}
	if d.d > 0 {
		return 0, fmt.Errorf("duration with days")
	}

	result := time.Nanosecond*time.Duration(d.ns) +
		time.Second*time.Duration(d.s) +
		time.Minute*time.Duration(d.n) +
		time.Hour*time.Duration(d.h)

	if d.negative {
		result *= -1
	}

	return result, nil
}

func ParseDuration(s string) (Duration, error) {
	if len(s) == 0 {
		return Duration{}, nil
	}

	var result Duration

	if s[0] == '-' {
		result.negative = true
		s = s[1:]
	}

	if len(s) == 0 {
		return Duration{}, fmt.Errorf("only negative sign presented")
	}

	pieses := make([]string, 0)

	nsec := 0

loop:
	for len(s) > 0 {
		l := s[0]
		s = s[1:]
		switch {
		case slices.Contains([]byte{'y', 'q', 'm', 'w', 'd', 'h', 'n', 's'}, l):
			var tmp []byte
			for len(s) > 0 {
				if s[0] >= '0' && s[0] <= '9' {
					tmp = append(tmp, s[0])
					s = s[1:]
				} else {
					break
				}
			}
			if len(tmp) == 0 {
				return Duration{}, fmt.Errorf("wrong format")
			}
			pieses = append(pieses, string(append([]byte{l}, tmp...)))

			v, err := strconv.ParseUint(string(tmp), 10, 64)
			if err != nil {
				return Duration{}, fmt.Errorf("wrong format")
			}

			switch l {
			case 'y':
				result.y = v
			case 'q':
				result.q = v
			case 'm':
				result.m = v
			case 'w':
				result.w = v
			case 'd':
				result.d = v
			case 'h':
				result.h = v
			case 'n':
				result.n = v
			case 's':
				result.s = v
				if l == 's' && len(s) > 0 && s[0] == '.' {
					pos := 1
					for ; pos < len(s) && isDigit(s, pos); pos++ {
					}
					nsec, _, _ = parseNanoseconds(s, pos)
					result.ns = uint64(nsec)
					break loop
				}
			}
		case l == '_':
			continue
		default:
			return Duration{}, fmt.Errorf("unexpected char: %s", string(l))
		}
	}

	return result, nil
}
