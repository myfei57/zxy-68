package receiver

import "cspplant/internal/temp"

func (r *Receiver) TemperatureRise(irradiance, ambient, flow float64) float64 {
	gain := temp.ThermalGain(irradiance, ambient)
	cooling := temp.Cooling(flow)
	value := gain - cooling
	if value < ambient {
		value = ambient
	}
	return value
}
