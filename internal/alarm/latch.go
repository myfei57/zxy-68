package alarm

import "cspplant/internal/receiver"

func (m *Manager) Confirm(recv *receiver.Receiver, id string, celsius float64) {
	// Re-evaluate the derate against the live temperature as the latch is
	// cleared, so the rating tracks the current condition instead of staying
	// pinned to the fault value. If the receiver has cooled, the derate recovers
	// in the same step the latch is released.
	recv.ApplyTemperature(celsius)
	delete(m.latches, id)
}
