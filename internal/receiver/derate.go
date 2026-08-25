package receiver

import "cspplant/internal/temp"

func (r *Receiver) Derate() float64 {
	return r.derate
}

func (r *Receiver) SetDerate(v float64) {
	r.derate = v
}

func (r *Receiver) ApplyTemperature(celsius float64) float64 {
	// Keep the derate consistent with the current temperature so that, once the
	// receiver cools, the rating recovers instead of being frozen at a stale
	// fault value. DerateFactor already returns 1.0 below 620 °C.
	r.derate = temp.DerateFactor(celsius)
	return r.derate
}
