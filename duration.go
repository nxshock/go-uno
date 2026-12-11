package uno

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"time"
)

type Duration struct {
	Negative    bool
	Years       uint64
	Quarters    uint64
	Months      uint64
	Weeks       uint64
	Days        uint64
	Hours       uint64
	Minutes     uint64
	Seconds     uint64
	Nanoseconds uint64
}

func (d *Duration) String() string {
	buf := new(bytes.Buffer)

	if d.Negative {
		buf.WriteString("-")
	}

	hasSep := false

	if d.Years > 0 {
		fmt.Fprintf(buf, "y%d", d.Years)
	}
	if d.Quarters > 0 {
		fmt.Fprintf(buf, "q%d", d.Quarters)
	}
	if d.Months > 0 {
		fmt.Fprintf(buf, "m%d", d.Months)
	}
	if d.Weeks > 0 {
		fmt.Fprintf(buf, "w%d", d.Weeks)
	}
	if d.Days > 0 {
		fmt.Fprintf(buf, "d%d", d.Days)
	}
	if d.Hours > 0 {
		if buf.Len() > 1 && !hasSep && d.Relative() {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "h%d", d.Hours)
	}
	if d.Minutes > 0 {
		if buf.Len() > 1 && !hasSep && d.Relative() {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "n%d", d.Minutes)
	}
	if d.Seconds > 0 {
		if buf.Len() > 1 && !hasSep && d.Relative() {
			buf.WriteString("_")
			hasSep = true
		}

		fmt.Fprintf(buf, "s%d", d.Seconds)
	}
	if d.Nanoseconds > 0 {
		if d.Seconds == 0 {
			fmt.Fprintf(buf, "s0.%09d", d.Nanoseconds)
		} else {
			fmt.Fprintf(buf, ".%09d", d.Nanoseconds)
		}
	}

	return buf.String()
}

func GetDuration(d time.Duration) Duration {
	var result Duration

	if d < 0 {
		result.Negative = true
		d *= -1
	}

	if h := time.Duration(d.Hours()); h >= 1 {
		result.Hours = uint64(h)
		d -= h * time.Hour
	}
	if m := time.Duration(d.Minutes()); m >= 1 {
		result.Minutes = uint64(m)
		d -= m * time.Minute
	}
	if s := time.Duration(d.Seconds()); s >= 1 {
		result.Seconds = uint64(s)
		d -= s * time.Second
	}
	result.Nanoseconds = uint64(d)

	return result
}

func (d *Duration) MarshalUno() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *Duration) UnmarshalUno(s []byte) (err error) {
	if len(s) == 0 {
		return nil
	}

	if s[0] == '-' {
		d.Negative = true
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
				d.Years = v
			case 'q':
				d.Quarters = v
			case 'm':
				d.Months = v
			case 'w':
				d.Weeks = v
			case 'd':
				d.Days = v
			case 'h':
				d.Hours = v
			case 'n':
				d.Minutes = v
			case 's':
				d.Seconds = v
				if l == 's' && len(s) > 0 && s[0] == '.' {
					pos := 1
					for ; pos < len(s) && isDigit(s, pos); pos++ {
					}
					nsec, err = parseNanoseconds(s, pos)
					if err != nil {
						return err
					}
					d.Nanoseconds = uint64(nsec)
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

func (d *Duration) Relative() bool {
	return d.Years > 0 || d.Quarters > 0 || d.Months > 0 || d.Weeks > 0 || d.Days > 0
}

func (d *Duration) Duration() (time.Duration, error) {
	if d.Relative() {
		return 0, ErrDurationIsRelative
	}

	result := time.Nanosecond*time.Duration(d.Nanoseconds) +
		time.Second*time.Duration(d.Seconds) +
		time.Minute*time.Duration(d.Minutes) +
		time.Hour*time.Duration(d.Hours)

	if d.Negative {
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
		result.Negative = true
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
				result.Years = v
			case 'q':
				result.Quarters = v
			case 'm':
				result.Months = v
			case 'w':
				result.Weeks = v
			case 'd':
				result.Days = v
			case 'h':
				result.Hours = v
			case 'n':
				result.Minutes = v
			case 's':
				result.Seconds = v
				if l == 's' && len(s) > 0 && s[0] == '.' {
					pos := 1
					for ; pos < len(s) && isDigit(s, pos); pos++ {
					}
					nsec, err = parseNanoseconds(s, pos)
					if err != nil {
						return Duration{}, err
					}
					result.Nanoseconds = uint64(nsec)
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
