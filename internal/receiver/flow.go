package receiver

import "errors"

var ErrNoFlow = errors.New("receiver: salt flow is not confirmed")

func (r *Receiver) ConfirmFlow(rate float64) bool {
	r.flowRate = rate
	r.flowConfirmed = true
	return r.flowConfirmed
}

func (r *Receiver) FlowRate() float64 {
	return r.flowRate
}

func (r *Receiver) FlowConfirmed() bool {
	return r.flowConfirmed
}
