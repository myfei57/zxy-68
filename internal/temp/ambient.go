package temp

import "math"

func SeasonalAmbient(dayOfYear int, hour float64) float64 {
	seasonal := 20.0 + 15.0*math.Sin(2*math.Pi*(float64(dayOfYear)-100.0)/365.0)
	diurnal := 6.0 * math.Sin(math.Pi*(hour-6.0)/14.0)
	if hour < 6 || hour > 20 {
		diurnal = 0
	}
	return seasonal + diurnal
}
