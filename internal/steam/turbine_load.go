package steam

import "cspplant/internal/receiver"

type TurbineLoad struct {
	Target float64 `json:"target"`
	Actual float64 `json:"actual"`
}

func (l *Loop) ApplyTurbineLoad(recv *receiver.Receiver, target float64) TurbineLoad {
	actual := target
	if !recv.MainValveOpen() {
		actual = target * 0.5
	}
	return TurbineLoad{Target: target, Actual: actual}
}
