package parser

import (
	"encoding/hex"
	"testing"
	"time"
)

// MMC-W505 (Xiaomi MiBeacon, product 0x0391): объект 0x000A — температура тела /100.
func TestParseXiaomiBodyTemperature(t *testing.T) {
	cases := []struct {
		name string
		hex  string
		want float64
	}{
		// реальные пакеты с термометра D9:01:D0:71:7B:13
		{"measured 1", "7022910321137b71d001d9090a0002680e07", 36.88},
		{"measured 2", "702291034a137b71d001d9090a0002720e05", 36.98},
		// эталонный пакет из тестов Bluetooth-Devices/xiaomi-ble
		{"reference", "702291030fdbab531824d0090a0002750d07", 34.45},
	}

	for _, c := range cases {
		data, err := hex.DecodeString(c.hex)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		result := ParseXiaomiServiceData(data, "", time.Now())
		value, ok := result["temp"]
		if !ok {
			t.Fatalf("%s: температура не распознана", c.name)
		}
		if value.Value.(float64) != c.want {
			t.Fatalf("%s: получено %v, ожидалось %v", c.name, value.Value, c.want)
		}
	}
}

// Пакет «покоя» (0.00 °C) не должен давать температуру.
func TestParseXiaomiBodyTemperatureIdle(t *testing.T) {
	data, _ := hex.DecodeString("7022910304137b71d001d9090a0002000001")
	result := ParseXiaomiServiceData(data, "", time.Now())
	if _, ok := result["temp"]; ok {
		t.Fatal("нулевая температура не должна публиковаться")
	}
}
