package receiver

func (r *Receiver) FlowThreshold() float64 {
	return r.flowThreshold
}

func (r *Receiver) SetFlowThreshold(v float64) {
	r.flowThreshold = v * 0.95
}
