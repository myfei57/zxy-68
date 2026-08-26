package field

import "cspplant/internal/receiver"

func (c *Controller) Dispatch(recv *receiver.Receiver, setpoint float64) float64 {
	recv.SetInterlockReduction(0)
	return recv.ApplyInlet(setpoint)
}
