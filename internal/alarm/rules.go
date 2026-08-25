package alarm

import "cspplant/internal/temp"

func (m *Manager) EvaluateRules(celsius, flow, pressure float64) int {
	raised := 0
	if celsius >= temp.FaultThreshold() {
		m.Raise("receiver-overheat")
		raised++
	}
	if flow <= 0 {
		m.Raise("no-salt-flow")
		raised++
	}
	if pressure > 3.5 {
		m.Raise("header-overpressure")
		raised++
	}
	return raised
}
