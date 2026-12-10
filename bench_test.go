package uno

import (
	"encoding/json"
	"testing"
	"time"
)

func BenchmarkMarshalUno(b *testing.B) {
	type S struct {
		Int           int
		Int8          int8
		Int16         int16
		Int32         int32
		Int64         int64
		Uint          uint
		Uint8         uint8
		Uint16        uint16
		Uint32        uint32
		Uint64        uint64
		Float32       float32
		Float64       float64
		Bool          bool
		String        string
		Time          time.Time
		Duration      time.Duration
		SliceOfString []string
		SliceOfInt    []int
	}

	s := S{
		Int:           -1,
		Int8:          -2,
		Int16:         -3,
		Int32:         -4,
		Int64:         -5,
		Uint:          6,
		Uint8:         7,
		Uint16:        8,
		Uint32:        9,
		Uint64:        10,
		Float32:       -0.11,
		Float64:       -0.12,
		Bool:          true,
		String:        "string",
		Time:          time.Date(2006, 5, 4, 3, 2, 1, 0, time.UTC),
		Duration:      -(time.Hour*12 + time.Minute*34 + time.Second*45 + time.Nanosecond*6),
		SliceOfString: []string{"val1", "val2", "val3"},
		SliceOfInt:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
	}
	for b.Loop() {
		Marshal(s)
	}
}

func BenchmarkMarshalJson(b *testing.B) {
	type S struct {
		Int           int
		Int8          int8
		Int16         int16
		Int32         int32
		Int64         int64
		Uint          uint
		Uint8         uint8
		Uint16        uint16
		Uint32        uint32
		Uint64        uint64
		Float32       float32
		Float64       float64
		Bool          bool
		String        string
		Time          time.Time
		Duration      time.Duration
		SliceOfString []string
		SliceOfInt    []int
	}

	s := S{
		Int:           -1,
		Int8:          -2,
		Int16:         -3,
		Int32:         -4,
		Int64:         -5,
		Uint:          6,
		Uint8:         7,
		Uint16:        8,
		Uint32:        9,
		Uint64:        10,
		Float32:       -0.11,
		Float64:       -0.12,
		Bool:          true,
		String:        "string",
		Time:          time.Date(2006, 5, 4, 3, 2, 1, 0, time.UTC),
		Duration:      -(time.Hour*12 + time.Minute*34 + time.Second*45 + time.Nanosecond*6),
		SliceOfString: []string{"val1", "val2", "val3"},
		SliceOfInt:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
	}

	for b.Loop() {
		json.Marshal(s)
	}
}

func BenchmarkUnmarshalUno(b *testing.B) {
	type S struct {
		Int           int
		Int8          int8
		Int16         int16
		Int32         int32
		Int64         int64
		Uint          uint
		Uint8         uint8
		Uint16        uint16
		Uint32        uint32
		Uint64        uint64
		Float32       float32
		Float64       float64
		Bool          bool
		String        string
		Time          time.Time
		Duration      time.Duration
		SliceOfString []string
		SliceOfInt    []int
	}

	str := `Int= -1
Int8= -2
Int16= -3
Int32= -4
Int64= -5
Uint= 6
Uint8= 7
Uint16= 8
Uint32= 9
Uint64= 10
Float32= -0.11
Float64= -0.12
Bool= true
String: string
Time= 2006-05-04_03:02:01z
Duration= -h12n34s45.000000006
SliceOfString:
- val1
- val2
- val3
SliceOfInt:
= 1
= 2
= 3
= 4
= 5
= 6
= 7
= 8
= 9
`

	s := S{}

	for b.Loop() {
		Unmarshal([]byte(str), &s)
	}
}

func BenchmarkUnmarshalJson(b *testing.B) {
	type S struct {
		Int           int
		Int8          int8
		Int16         int16
		Int32         int32
		Int64         int64
		Uint          uint
		Uint8         uint8
		Uint16        uint16
		Uint32        uint32
		Uint64        uint64
		Float32       float32
		Float64       float64
		Bool          bool
		String        string
		Time          time.Time
		Duration      time.Duration
		SliceOfString []string
		SliceOfInt    []int
	}

	str := `{"Int":-1,"Int8":-2,"Int16":-3,"Int32":-4,"Int64":-5,"Uint":6,"Uint8":7,"Uint16":8,"Uint32":9,"Uint64":10,"Float32":-0.11,"Float64":-0.12,"Bool":true,"String":"string","Time":"2006-05-04T03:02:01Z","Duration":-45285000000006,"SliceOfString":["val1","val2","val3"],"SliceOfInt":[1,2,3,4,5,6,7,8,9]}`

	s := S{}

	for b.Loop() {
		json.Unmarshal([]byte(str), &s)
	}
}
