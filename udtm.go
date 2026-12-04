package uno

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

var errLeadingInt = errors.New("time: bad [0-9]*") // never printed
var errBad = errors.New("bad value for field")     // placeholder not passed to user
var errAtoi = errors.New("time: invalid number")   // never printed, just needs to be non-nil for return by atoi

func parseOffsetStr(s string) time.Duration {
	fields := strings.Split(s, ":")
	hours, _ := strconv.ParseInt(fields[0], 10, 8)
	minutes, _ := strconv.ParseInt(fields[1], 10, 8)

	sign := 1
	if s[0] == '-' {
		sign = -1
	}

	return time.Duration(hours)*time.Hour + time.Duration(sign)*time.Duration(minutes)*time.Minute
}

func formatDuration(d time.Duration) string {
	sb := new(strings.Builder)

	var sign = ""
	if d > 0 {
		sign = "+"
	} else {
		sign = "-"
		d = -d
	}

	if hours := d.Hours(); hours >= 1 {
		fmt.Fprintf(sb, "h%d", int(hours))
		d = d - time.Duration(hours)*time.Hour
	}
	if minutes := d.Minutes(); minutes >= 1 {
		fmt.Fprintf(sb, "n%d", int(minutes))
		d = d - time.Duration(minutes)*time.Minute
	}
	if seconds := d.Seconds(); seconds > 0 {
		fmt.Fprintf(sb, "s%.9f", seconds)
		d = d - time.Duration(seconds)*time.Minute
	}

	return sign + sb.String()
}

func formatTime(t time.Time) string {
	dt := t.Format("2006-01-02_15:04:05.999999999")

	if t.Location() == time.UTC {
		return dt + "z"
	}

	return dt + formatDuration(parseOffsetStr(t.Format("-07:00")))
}

// isDigit reports whether s[i] is in range and is a decimal digit.
func isDigit[bytes []byte | string](s bytes, i int) bool {
	if len(s) <= i {
		return false
	}
	c := s[i]
	return '0' <= c && c <= '9'
}

func isLeap(year int) bool {
	// year%4 == 0 && (year%100 != 0 || year%400 == 0)
	// Bottom 2 bits must be clear.
	// For multiples of 25, bottom 4 bits must be clear.
	// Thanks to Cassio Neri for this trick.
	mask := 0xf
	if year%25 != 0 {
		mask = 3
	}
	return year&mask == 0
}

func daysIn(m time.Month, year int) int {
	if m == time.February {
		if isLeap(year) {
			return 29
		}
		return 28
	}
	// With the special case of February eliminated, the pattern is
	//	31 30 31 30 31 30 31 31 30 31 30 31
	// Adding m&1 produces the basic alternation;
	// adding (m>>3)&1 inverts the alternation starting in August.
	return 30 + int((m+m>>3)&1)
}

func commaOrPeriod(b byte) bool {
	return b == '.' || b == ','
}

// leadingInt consumes the leading [0-9]* from s.
func leadingInt[bytes []byte | string](s bytes) (x uint64, rem bytes, err error) {
	i := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if x > 1<<63/10 {
			// overflow
			return 0, rem, errLeadingInt
		}
		x = x*10 + uint64(c) - '0'
		if x > 1<<63 {
			// overflow
			return 0, rem, errLeadingInt
		}
	}
	return x, s[i:], nil
}

// Duplicates functionality in strconv, but avoids dependency.
func atoi[bytes []byte | string](s bytes) (x int, err error) {
	neg := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	q, rem, err := leadingInt(s)
	x = int(q)
	if err != nil || len(rem) > 0 {
		return 0, errAtoi
	}
	if neg {
		x = -x
	}
	return x, nil
}

func parseNanoseconds[bytes []byte | string](value bytes, nbytes int) (ns int, rangeErrString string, err error) {
	if !commaOrPeriod(value[0]) {
		err = errBad
		return
	}
	if nbytes > 10 {
		value = value[:10]
		nbytes = 10
	}
	if ns, err = atoi(value[1:nbytes]); err != nil {
		return
	}
	if ns < 0 {
		rangeErrString = "fractional second"
		return
	}
	// We need nanoseconds, which means scaling by the number
	// of missing digits in the format, maximum length 10.
	scaleDigits := 10 - nbytes
	for i := 0; i < scaleDigits; i++ {
		ns *= 10
	}
	return
}

func parseDuration(s string) (time.Duration, error) {
	if len(s) == 0 {
		return 0, nil
	}

	isNegative := false
	if s[0] == '-' {
		isNegative = true
		s = s[1:]
	}

	if len(s) == 0 {
		return 0, fmt.Errorf("only negative sign presented")
	}

	pieses := make([]string, 0)

	nsec := 0

loop:
	for len(s) > 0 {
		l := s[0]
		s = s[1:]
		switch {
		case slices.Contains([]byte{'h', 'n', 's'}, l):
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
				return 0, fmt.Errorf("wrong format")
			}
			pieses = append(pieses, string(append([]byte{l}, tmp...)))

			if l == 's' && len(s) > 0 && s[0] == '.' {
				pos := 1
				for ; pos < len(s) && isDigit(s, pos); pos++ {
				}
				nsec, _, _ = parseNanoseconds(s, pos)
				break loop
			}
		default:
			return 0, fmt.Errorf("unexpected char: %s", string(l))
		}
	}

	var result time.Duration

	for _, piece := range pieses {
		n, _ := strconv.ParseUint(string(piece[1:]), 10, 64)
		switch piece[0] {
		case 'h':
			result += time.Hour * time.Duration(n)
		case 'n':
			result += time.Minute * time.Duration(n)
		case 's':
			result += time.Second * time.Duration(n)
		}
	}
	if nsec > 0 {
		result += time.Nanosecond * time.Duration(nsec)
	}
	if isNegative {
		result = -result
	}

	return result, nil
}

func parseTimeZone(s []byte) (hr int, mm int, isNegative bool, err error) {
	if len(s) == 0 {
		return 0, 0, false, nil
	}

	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		isNegative = true
		s = s[1:]
	}

	if len(s) == 0 {
		return 0, 0, false, fmt.Errorf("only negative sign presented")
	}

	for len(s) > 0 {
		l := s[0]
		s = s[1:]
		switch {
		case slices.Contains([]byte{'h', 'n'}, l):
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
				return 0, 0, false, fmt.Errorf("wrong format")
			}
			n, _ := strconv.ParseUint(string(tmp), 10, 64)
			switch l {
			case 'h':
				hr = int(n)
			case 'n':
				mm = int(n)
			}
		default:
			return 0, 0, false, fmt.Errorf("unexpected char: %s", string(l))
		}
	}

	return
}

func zoneOffsetName(hr int, mm int, isNegative bool) string {
	s := "+"
	if isNegative {
		s = "-"
	}

	return fmt.Sprintf("UTC%s%02d:%02d", s, hr, mm)
}

func parseTime(str []byte) (rest []byte, h int, m int, s int, n int, err error) {
	if len(str) < len("15:04:05") {
		err = ErrInvalidTimeLayout
		return
	}

	parseUint := func(s []byte, min, max int) (x int) {
		for _, c := range []byte(s) {
			if c < '0' || '9' < c {
				err = ErrInvalidTimeLayout
				return min
			}
			x = x*10 + int(c) - '0'
		}
		if x < min || max < x {
			err = ErrInvalidTimeLayout
			return min
		}
		return x
	}

	h = parseUint(str[0:2], 0, 23) // e.g., 15
	m = parseUint(str[3:5], 0, 59) // e.g., 04
	s = parseUint(str[6:8], 0, 59) // e.g., 05

	if err != nil || !(str[2] == ':' && str[5] == ':') {
		err = ErrInvalidTimeLayout
		return
	}

	if len(str) == len("15:04:05") {
		return
	}

	str = str[8:]

	// Parse the fractional second.
	if len(str) >= 2 && str[0] == '.' && isDigit(str, 1) {
		pos := 2
		for ; pos < len(str) && isDigit(str, pos); pos++ {
		}
		n, _, _ = parseNanoseconds(str, pos)
		str = str[pos:]
	}

	if len(str) == 0 {
		return
	}

	rest = str

	return
}

func parseDateTime[bytes string | []byte](s bytes) (t time.Time, err error) {
	year := 0
	month := 1
	day := 1
	hour := 0
	min := 0
	sec := 0
	nsec := 0

	parseUint := func(s bytes, min, max int) (x int) {
		for _, c := range []byte(s) {
			if c < '0' || '9' < c {
				err = ErrInvalidTimeLayout
				return min
			}
			x = x*10 + int(c) - '0'
		}
		if x < min || max < x {
			err = ErrInvalidTimeLayout
			return min
		}
		return x
	}

	if len(s) < 8 {
		err = ErrInvalidTimeLayout
		return
	}

	if s[4] == '-' && s[7] == '-' {
		year = parseUint(s[0:4], 0, 9999)                            // e.g., 2006
		month = parseUint(s[5:7], 1, 12)                             // e.g., 01
		day = parseUint(s[8:10], 1, daysIn(time.Month(month), year)) // e.g., 02

		if err != nil {
			return
		}

		if len(s) == 10 {
			return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.Local), nil
		}

		if s[10] == 'z' {
			return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.UTC), nil
		}

		if s[10] != '_' {
			err = ErrInvalidTimeLayout
			return
		}

		s = s[11:]
	}

	var tzStr []byte

	tzStr, hour, min, sec, nsec, err = parseTime([]byte(s))
	if err != nil {
		return
	}
	if len(tzStr) == 0 {
		return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.Local), nil
	}
	if tzStr[0] == 'z' {
		return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.UTC), nil
	}

	// Parse the time zone.
	if len(s) != 1 || s[0] != 'z' {
		hr := 0
		mm := 0
		isNegative := false
		hr, mm, isNegative, err = parseTimeZone([]byte(tzStr))
		if err != nil {
			return
		}

		zoneOffset := (hr*60 + mm) * 60
		offsetDuration := time.Hour*time.Duration(hr) + time.Minute*time.Duration(mm)

		if isNegative {
			zoneOffset *= -1
			offsetDuration *= -1
		}

		return time.Date(year, time.Month(month), day, hour, min, sec, nsec, time.FixedZone(zoneOffsetName(hr, mm, isNegative), zoneOffset)), nil
	}

	return time.Time{}, ErrInvalidTimeLayout
}
