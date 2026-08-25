package field

import "cspplant/internal/receiver"

func (c *Controller) Dispatch(recv *receiver.Receiver, setpoint float64) float64 {
	return recv.ApplyInlet(setpoint)
}
