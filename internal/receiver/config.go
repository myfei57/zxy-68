package receiver

type Config struct {
	FlowThreshold      float64
	InletSetpoint      float64
	InterlockReduction float64
}

func (r *Receiver) Config() Config {
	return Config{
		FlowThreshold:      r.flowThreshold,
		InletSetpoint:      r.inletSetpoint,
		InterlockReduction: r.interlockReduction,
	}
}

func (r *Receiver) Reset() {
	r.flowConfirmed = false
	r.flowRate = 0
	r.headerPressure = 0
	r.mainValveOpen = false
	r.derate = 1.0
	r.inletSetpoint = 0
	r.interlockReduction = 0
}
