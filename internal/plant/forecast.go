package plant

import (
	"cspplant/internal/field"
	"cspplant/internal/temp"
)

type ForecastPoint struct {
	Hour        float64 `json:"hour"`
	Irradiance  float64 `json:"irradiance"`
	Ambient     float64 `json:"ambient"`
	Temperature float64 `json:"temperature"`
	Power       float64 `json:"power"`
}

func (p *Plant) Forecast(dayOfYear int, cloudCover float64) []ForecastPoint {
	flow := p.Receiver.FlowRate()
	points := make([]ForecastPoint, 0, 15)
	for hour := 6.0; hour <= 20.0; hour++ {
		irradiance := field.ClearSkyIrradiance(hour, cloudCover)
		ambient := temp.SeasonalAmbient(dayOfYear, hour)
		celsius := p.Receiver.TemperatureRise(irradiance, ambient, flow)
		power := p.Receiver.PowerOutput(irradiance, flow)
		points = append(points, ForecastPoint{
			Hour:        hour,
			Irradiance:  irradiance,
			Ambient:     ambient,
			Temperature: celsius,
			Power:       power,
		})
	}
	return points
}
