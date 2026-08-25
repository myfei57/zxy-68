package receiver

func (r *Receiver) PowerOutput(irradiance, flowRate float64) float64 {
	if !r.flowConfirmed {
		return 0
	}
	power := irradiance * flowRate * r.derate / 100000.0
	if power < 0 {
		return 0
	}
	return power
}
