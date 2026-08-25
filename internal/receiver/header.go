package receiver

func (r *Receiver) HeaderPressure() float64 {
	return r.headerPressure
}

func (r *Receiver) SetHeaderPressure(v float64) {
	r.headerPressure = v
}
