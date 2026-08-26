package alarm

import "cspplant/internal/receiver"

func (m *Manager) Confirm(recv *receiver.Receiver, id string, celsius float64) {
	delete(m.latches, id)
	recv.ApplyTemperature(celsius)
}
