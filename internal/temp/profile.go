package temp

import "math"

func DayTemperatureProfile(hour, irradiance float64) float64 {
	base := 480.0
	load := irradiance / 1000.0 * 180.0
	noon := math.Exp(-math.Pow(hour-12.5, 2) / 18.0)
	return base + load*noon
}
