package salt

import "cspplant/internal/receiver"

func (l *Loop) StartPump() {
	l.pumpRunning = true
	l.RampPump(100)
}

func (l *Loop) StopPump() {
	l.pumpRunning = false
	l.pumpLevel = 0
}

func (l *Loop) RampPump(level float64) {
	l.pumpLevel = level
}

func (l *Loop) Startup(recv *receiver.Receiver) error {
	if !recv.FlowConfirmed() {
		return receiver.ErrNoFlow
	}
	l.StartPump()
	return nil
}
