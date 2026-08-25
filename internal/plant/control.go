package plant

func (p *Plant) RampLoad(target float64) float64 {
	current := p.Receiver.InletSetpoint()
	step := 5.0
	if target > current {
		for current < target {
			current += step
			if current > target {
				current = target
			}
		}
	} else {
		for current > target {
			current -= step
			if current < target {
				current = target
			}
		}
	}
	return p.Dispatch(current)
}

func (p *Plant) SetInterlockReduction(value float64) {
	p.Receiver.SetInterlockReduction(value)
	p.Receiver.ApplyInlet(p.Receiver.InletSetpoint())
}

type HeaderStatus struct {
	Pressure float64 `json:"pressure"`
	State    string  `json:"state"`
}

func (p *Plant) HeaderStatus() HeaderStatus {
	pressure := p.Receiver.HeaderPressure()
	if pressure > 3.5 {
		return HeaderStatus{Pressure: pressure, State: "overpressure"}
	}
	return HeaderStatus{Pressure: pressure, State: "normal"}
}

func (p *Plant) TurbineLoad(target float64) float64 {
	return p.Steam.ApplyTurbineLoad(p.Receiver, target).Actual
}
