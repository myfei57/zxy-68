package field

import "math"

func ClearSkyIrradiance(hour, cloudCover float64) float64 {
	if hour < 0 || hour > 24 {
		return 0
	}
	noon := 12.5
	spread := 7.0
	base := math.Exp(-math.Pow(hour-noon, 2) / (2 * spread * spread))
	irradiance := base * 1000.0
	irradiance *= 1.0 - 0.9*cloudCover
	if irradiance < 0 {
		irradiance = 0
	}
	return irradiance
}
