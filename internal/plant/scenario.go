package plant

import (
	"cspplant/internal/heliostat"
	"cspplant/internal/ns"
)

type DayResult struct {
	Energy          float64 `json:"energy"`
	PeakIrradiance  float64 `json:"peak_irradiance"`
	PeakTemperature float64 `json:"peak_temperature"`
	Cycles          int     `json:"cycles"`
}

type MirrorInfo struct {
	ID        string  `json:"id"`
	Zone      string  `json:"zone"`
	Azimuth   float64 `json:"azimuth"`
	Elevation float64 `json:"elevation"`
	Manual    bool    `json:"manual"`
	Excluded  bool    `json:"excluded"`
	Wet       bool    `json:"wet"`
}

func (p *Plant) RunDay(cloudCover float64) (DayResult, error) {
	result := DayResult{}
	for hour := 6.0; hour <= 20.0; hour++ {
		report, err := p.DailyCycle(hour, cloudCover)
		if err != nil {
			return result, err
		}
		result.Energy += report.Power
		if report.Irradiance > result.PeakIrradiance {
			result.PeakIrradiance = report.Irradiance
		}
		if report.Temperature > result.PeakTemperature {
			result.PeakTemperature = report.Temperature
		}
		result.Cycles++
	}
	return result, nil
}

func (p *Plant) RunStartupSequence(flowRate float64) error {
	p.Receiver.ConfirmFlow(flowRate)
	return p.Startup()
}

func (p *Plant) Reset() {
	p.Receiver.Reset()
	p.Salt.Reset()
	p.Alarm.ClearAll()
	p.Audit.Record("plant", "system reset")
}

func (p *Plant) AddMirror(id string, zone ns.Zone) bool {
	return p.Field.AddMirror(id, zone)
}

func (p *Plant) RemoveMirror(id string) bool {
	return p.Field.RemoveMirror(id)
}

func (p *Plant) Stow() int {
	return p.Field.Stow()
}

func (p *Plant) Mirrors() []MirrorInfo {
	out := make([]MirrorInfo, 0)
	for _, h := range p.Field.Field().All() {
		out = append(out, mirrorInfo(h))
	}
	return out
}

func mirrorInfo(h *heliostat.Heliostat) MirrorInfo {
	return MirrorInfo{
		ID:        h.ID,
		Zone:      h.Zone.Key(),
		Azimuth:   h.Azimuth,
		Elevation: h.Elevation,
		Manual:    h.Manual,
		Excluded:  h.Excluded,
		Wet:       h.Wet,
	}
}
