package plant

import "cspplant/internal/receiver"

func (p *Plant) DetectAnomalies(headerLimit float64) []string {
	limits := receiver.DefaultLimits()
	limits.MaxHeaderPressure = headerLimit
	anomalies := make([]string, 0)
	_, issues := p.Receiver.WithinLimits(limits, p.Receiver.Temperature(), p.Receiver.HeaderPressure(), p.Receiver.FlowRate())
	anomalies = append(anomalies, issues...)
	if !p.Receiver.FlowConfirmed() && p.Salt.PumpRunning() {
		anomalies = append(anomalies, "pump-running-without-flow")
	}
	for _, h := range p.Field.Field().All() {
		if h.Wet {
			anomalies = append(anomalies, "wet-drive:"+h.ID)
		}
	}
	return anomalies
}
