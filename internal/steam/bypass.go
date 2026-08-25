package steam

import "cspplant/internal/receiver"

func (l *Loop) LoadShed(recv *receiver.Receiver) {
	l.OpenBypass()
	recv.SetMainValve(false)
	recv.SetSteamPressure(7.0)
}
