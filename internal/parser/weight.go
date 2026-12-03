package parser

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/avaksru/ble2homed/pkg/types"
)

// parseWeightScale разбирает service data Weight Scale (0x181D).
//
// Формат GATT Weight Scale:
//
//	flags (1 байт): bit0 — единицы (0 = SI, 1 = imperial); bit1 — есть timestamp;
//	                bit2 — есть user id; bit3 — есть BMI и рост.
//	weight (uint16, little-endian): SI — шаг 0.005 кг, imperial — шаг 0.01 lb.
//
// Xiaomi Mi Scale (XMTZC01HM/02HM/04HM/05HM, имя "MI SCALE2") вещает именно так.
func parseWeightScale(data []byte, now time.Time) map[string]types.ParsedValue {
	result := make(map[string]types.ParsedValue)

	if len(data) < 3 {
		return result
	}

	flags := data[0]
	raw := binary.LittleEndian.Uint16(data[1:3])

	var kilograms float64
	if flags&0x01 != 0 {
		// imperial: 0.01 lb
		kilograms = float64(raw) * 0.01 * 0.45359237
	} else {
		// SI: 0.005 kg
		kilograms = float64(raw) * 0.005
	}

	// 0 — весы без нагрузки / сход с весов, такое значение не публикуем.
	if kilograms < 1 {
		return result
	}

	result["weight"] = types.ParsedValue{
		Value:     math.Round(kilograms*100) / 100,
		Unit:      "kg",
		Type:      "weight",
		Source:    "Weight Scale",
		Timestamp: now,
	}

	return result
}
