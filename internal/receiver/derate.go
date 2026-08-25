package receiver

import "cspplant/internal/temp"

func (r *Receiver) Derate() float64 {
	return r.derate
}

func (r *Receiver) SetDerate(v float64) {
	r.derate = v
}

func (r *Receiver) ApplyTemperature(celsius float64) float64 {
	if celsius < 620 {
		return r.derate
	}
	r.derate = temp.DerateFactor(celsius)
	return r.derate
}
