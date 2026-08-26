package receiver

func (r *Receiver) MainValveOpen() bool {
	return r.mainValveOpen
}

func (r *Receiver) SetMainValve(open bool) {
	r.mainValveOpen = open
}

func (r *Receiver) SteamPressure() float64 {
	return r.steamPressure
}

func (r *Receiver) SetSteamPressure(v float64) {
	r.steamPressure = v
}
