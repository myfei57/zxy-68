package plant

import (
	"errors"

	"cspplant/internal/field"
	"cspplant/internal/heliostat"
	"cspplant/internal/ns"
	"cspplant/internal/temp"
	"cspplant/internal/wash"
)

var ErrStartupNoFlow = errors.New("plant: receiver flow is not confirmed before startup")

type CycleReport struct {
	Irradiance  float64 `json:"irradiance"`
	Azimuth     float64 `json:"azimuth"`
	Temperature float64 `json:"temperature"`
	Power       float64 `json:"power"`
	Derate      float64 `json:"derate"`
	AuditTotal  int     `json:"audit_total"`
}

func (p *Plant) Startup() error {
	if !p.Receiver.FlowConfirmed() {
		return ErrStartupNoFlow
	}
	if err := p.Salt.Startup(p.Receiver); err != nil {
		return err
	}
	p.Steam.OpenBypass()
	p.Receiver.SetMainValve(true)
	p.Audit.Record("plant", "startup completed")
	return nil
}

func (p *Plant) DailyCycle(hour, cloudCover float64) (CycleReport, error) {
	irradiance := field.ClearSkyIrradiance(hour, cloudCover)
	p.Field.SetIrradiance(irradiance)
	azimuth, err := p.Field.TrackCycle()
	if err != nil {
		return CycleReport{}, err
	}
	sun := heliostat.SunPositionAt(hour)
	p.Field.Field().TrackSunWithTilt(sun)
	ambient := temp.DayTemperatureProfile(hour, irradiance)
	celsius := p.Receiver.TemperatureRise(irradiance, ambient, p.Receiver.FlowRate())
	p.Receiver.SetTemperature(celsius)
	p.Receiver.ApplyTemperature(celsius)
	p.Alarm.EvaluateRules(celsius, p.Receiver.FlowRate(), p.Receiver.HeaderPressure())
	power := p.Receiver.PowerOutput(irradiance, p.Receiver.FlowRate())
	summary, err := p.Audit.Summarize()
	auditTotal := 0
	if err == nil {
		auditTotal = summary.Total
	}
	return CycleReport{
		Irradiance:  irradiance,
		Azimuth:     azimuth,
		Temperature: celsius,
		Power:       power,
		Derate:      p.Receiver.Derate(),
		AuditTotal:  auditTotal,
	}, nil
}

func (p *Plant) EmergencyStop() error {
	p.Alarm.Raise("receiver-overheat")
	p.Receiver.SetDerate(0.4)
	p.Salt.StopPump()
	p.Steam.CloseBypass()
	p.Receiver.SetMainValve(false)
	_, err := p.Audit.Record("plant", "emergency stop")
	return err
}

func (p *Plant) LoadShed() {
	p.Steam.LoadShed(p.Receiver)
}

func (p *Plant) SwitchTanks() {
	p.Salt.SwitchTanks(p.Receiver)
}

func (p *Plant) ConfirmAlarm(celsius float64) {
	p.Alarm.Confirm(p.Receiver, "receiver-overheat", celsius)
}

func (p *Plant) Dispatch(setpoint float64) float64 {
	return p.Field.Dispatch(p.Receiver, setpoint)
}

func (p *Plant) ManualOverride(zone ns.Zone, azimuth, elevation float64) int {
	return p.Field.ManualOverride(zone, azimuth, elevation)
}

func (p *Plant) Sweep(zone ns.Zone, azimuth, elevation float64) int {
	return p.Field.Sweep(zone, azimuth, elevation)
}

func (p *Plant) WashCycle(zone ns.Zone) wash.CycleReport {
	return p.Wash.RunWashCycle(p.Field.Field(), zone)
}
