package salt

import "cspplant/internal/receiver"

func (l *Loop) StopCold() {
	l.coldRunning = false
}

func (l *Loop) StartCold() {
	l.coldRunning = true
}

func (l *Loop) StartHot() {
	l.hotRunning = true
}

func (l *Loop) SwitchTanks(recv *receiver.Receiver) {
	l.StopCold()
	l.StartHot()
	recv.SetHeaderPressure(2.0)
}
