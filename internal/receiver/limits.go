package receiver

type Limits struct {
	MaxHeaderPressure float64
	MaxTemperature    float64
	MinFlowRate       float64
}

func DefaultLimits() Limits {
	return Limits{
		MaxHeaderPressure: 3.5,
		MaxTemperature:    700,
		MinFlowRate:       50,
	}
}

func (r *Receiver) WithinLimits(limits Limits, temperature, pressure, flow float64) (bool, []string) {
	issues := make([]string, 0)
	if pressure > limits.MaxHeaderPressure {
		issues = append(issues, "header-pressure-high")
	}
	if temperature > limits.MaxTemperature {
		issues = append(issues, "receiver-overheat")
	}
	if flow < limits.MinFlowRate {
		issues = append(issues, "low-flow")
	}
	return len(issues) == 0, issues
}
