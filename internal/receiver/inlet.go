package receiver

func (r *Receiver) InletSetpoint() float64 {
	return r.inletSetpoint
}

func (r *Receiver) InterlockReduction() float64 {
	return r.interlockReduction
}

func (r *Receiver) SetInterlockReduction(v float64) {
	r.interlockReduction = v
}

func (r *Receiver) ApplyInlet(dispatch float64) float64 {
	if r.interlockReduction > 0 {
		r.inletSetpoint = r.interlockReduction
		return r.inletSetpoint
	}
	r.inletSetpoint = dispatch
	return r.inletSetpoint
}
