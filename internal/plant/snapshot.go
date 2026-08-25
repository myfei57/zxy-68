package plant

type MirrorSnapshot struct {
	Irradiance float64 `json:"irradiance"`
	Azimuth    float64 `json:"azimuth"`
	Elevation  float64 `json:"elevation"`
}

type ReceiverSnapshot struct {
	FlowConfirmed   bool    `json:"flow_confirmed"`
	FlowRate        float64 `json:"flow_rate"`
	HeaderPressure  float64 `json:"header_pressure"`
	MainValveOpen   bool    `json:"main_valve_open"`
	Derate          float64 `json:"derate"`
	FlowThreshold   float64 `json:"flow_threshold"`
	InletSetpoint   float64 `json:"inlet_setpoint"`
	InterlockReduce float64 `json:"interlock_reduction"`
	Temperature     float64 `json:"temperature"`
	Power           float64 `json:"power"`
}

type SaltSnapshot struct {
	PumpRunning bool    `json:"pump_running"`
	PumpLevel   float64 `json:"pump_level"`
	ColdRunning bool    `json:"cold_running"`
	HotRunning  bool    `json:"hot_running"`
	Calibration float64 `json:"calibration"`
	ColdLevel   float64 `json:"cold_level"`
	HotLevel    float64 `json:"hot_level"`
}

type AlarmSnapshot struct {
	Latched  bool   `json:"latched"`
	Severity string `json:"severity"`
}

type SteamSnapshot struct {
	BypassOpen bool    `json:"bypass_open"`
	Pressure   float64 `json:"pressure"`
}

func (p *Plant) Snapshot() map[string]any {
	irr, _ := p.Field.DurableIrradiance()
	levels := p.Salt.TankLevels()
	return map[string]any{
		"mirror": MirrorSnapshot{
			Irradiance: p.Field.CurrentIrradiance(),
			Azimuth:    irr * 0.05,
			Elevation:  irr * 0.03,
		},
		"receiver": ReceiverSnapshot{
			FlowConfirmed:   p.Receiver.FlowConfirmed(),
			FlowRate:        p.Receiver.FlowRate(),
			HeaderPressure:  p.Receiver.HeaderPressure(),
			MainValveOpen:   p.Receiver.MainValveOpen(),
			Derate:          p.Receiver.Derate(),
			FlowThreshold:   p.Receiver.FlowThreshold(),
			InletSetpoint:   p.Receiver.InletSetpoint(),
			InterlockReduce: p.Receiver.InterlockReduction(),
			Temperature:     p.Receiver.Temperature(),
			Power:           p.Receiver.PowerOutput(p.Field.CurrentIrradiance(), p.Receiver.FlowRate()),
		},
		"salt": SaltSnapshot{
			PumpRunning: p.Salt.PumpRunning(),
			PumpLevel:   p.Salt.PumpLevel(),
			ColdRunning: p.Salt.ColdRunning(),
			HotRunning:  p.Salt.HotRunning(),
			Calibration: p.Salt.CalibrationCoeff(),
			ColdLevel:   levels.Cold,
			HotLevel:    levels.Hot,
		},
		"alarms": AlarmSnapshot{
			Latched:  p.Alarm.Latched("receiver-overheat"),
			Severity: p.Alarm.Severity("receiver-overheat").String(),
		},
		"steam": SteamSnapshot{
			BypassOpen: p.Steam.BypassOpen(),
			Pressure:   p.Steam.Pressure(p.Receiver.MainValveOpen()),
		},
	}
}
