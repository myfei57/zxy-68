package plant

import (
	"cspplant/internal/field"
	"cspplant/internal/heliostat"
	"cspplant/internal/steam"
	"cspplant/internal/temp"
)

type Telemetry struct {
	Irradiance     float64           `json:"irradiance"`
	Ambient        float64           `json:"ambient"`
	Temperature    float64           `json:"temperature"`
	HeaderPressure float64           `json:"header_pressure"`
	ExpectedHeader float64           `json:"expected_header_pressure"`
	TurbinePower   float64           `json:"turbine_power"`
	MirrorCount    int               `json:"mirror_count"`
	AngleError     float64           `json:"angle_error"`
	BlockedRatio   float64           `json:"blocked_ratio"`
	AimStrategy    field.AimStrategy `json:"aim_strategy"`
	LatchedAlarms  []string          `json:"latched_alarms"`
	ReceiverConfig map[string]any    `json:"receiver_config"`
	SaltConfig     map[string]any    `json:"salt_config"`
}

func (p *Plant) Telemetry() Telemetry {
	irradiance := p.Field.CurrentIrradiance()
	flow := p.Receiver.FlowRate()
	ambient := temp.DayTemperatureProfile(12.5, irradiance)
	celsius := p.Receiver.TemperatureRise(irradiance, ambient, flow)
	sun := heliostat.SunPositionAt(12.5)
	tilt, _ := heliostat.AimNormal(sun)
	angleErr := heliostat.AngleDiff(tilt, p.Receiver.InletSetpoint())
	return Telemetry{
		Irradiance:     irradiance,
		Ambient:        ambient,
		Temperature:    celsius,
		HeaderPressure: p.Receiver.HeaderPressure(),
		ExpectedHeader: p.Salt.ExpectedHeaderPressure(),
		TurbinePower:   steam.TurbinePower(flow),
		MirrorCount:    p.Field.MirrorCount(),
		AngleError:     angleErr,
		BlockedRatio:   p.Field.BlockedRatio(),
		AimStrategy:    p.Field.Strategy(),
		LatchedAlarms:  p.Alarm.List(),
		ReceiverConfig: map[string]any{"config": p.Receiver.Config()},
		SaltConfig:     map[string]any{"config": p.Salt.Config()},
	}
}
