package temp

func ThermalGain(irradiance, ambient float64) float64 {
	return ambient + irradiance*0.04
}

func Cooling(flow float64) float64 {
	if flow <= 0 {
		return 0
	}
	ratio := flow / 1000.0
	if ratio > 1 {
		ratio = 1
	}
	return ratio * 45.0
}
