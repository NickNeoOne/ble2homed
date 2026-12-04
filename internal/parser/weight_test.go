package parser

import (
	"encoding/hex"
	"testing"
	"time"
)

// Реальные пакеты Mi Scale ("MI SCALE2"), снятые сниффером.
func TestParseWeightScaleXiaomi(t *testing.T) {
	cases := []struct {
		hex  string
		want float64
	}{
		{"02fc53b20702180d131a", 107.5},
		{"024c54b20702180d1404", 107.9},
		{"02c454b20702180d131e", 108.5},
		{"02c855b20702180d1329", 109.8},
		{"22c454b20702180d131e", 108.5},
		{"821400b20702180d1418", 0.1},
		{"820000b20702180d1418", 0},
		{"016400", 0.45},
	}

	for _, c := range cases {
		data, err := hex.DecodeString(c.hex)
		if err != nil {
			t.Fatalf("%s: %v", c.hex, err)
		}
		result := parseWeightScale(data, time.Now())
		value, ok := result["weight"]
		if c.want == 0 {
			if ok {
				t.Fatalf("%s: ожидалось отсутствие веса, получено %v", c.hex, value.Value)
			}
			continue
		}
		if !ok {
			t.Fatalf("%s: вес не распознан", c.hex)
		}
		if value.Value.(float64) != c.want {
			t.Fatalf("%s: получено %v, ожидалось %v", c.hex, value.Value, c.want)
		}
		if value.Unit != "kg" || value.Type != "weight" {
			t.Fatalf("%s: unit/type = %q/%q", c.hex, value.Unit, value.Type)
		}
	}
}
