package wash

import (
	"cspplant/internal/heliostat"
	"cspplant/internal/ns"
)

func (c *Cart) StopReturnPump() {
	c.returnPumpRunning = false
}

func (c *Cart) DrainTank() {
	if c.returnPumpRunning {
		c.siphonBack = true
	}
	c.tankLevel = 0
}

func (c *Cart) Shutdown(hel *heliostat.Field, zone ns.Zone) {
	// 先停回水泵、再排残水：停泵后母管不再连通水箱，排水时不会经母管虹吸把水箱水倒灌进驱动箱。
	c.StopReturnPump()
	c.DrainTank()
	for _, h := range hel.InZone(zone) {
		hel.MarkWet(h.ID, c.siphonBack)
	}
}
