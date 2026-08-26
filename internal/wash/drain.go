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
	c.StopReturnPump()
	c.DrainTank()
	for _, h := range hel.InZone(zone) {
		hel.MarkWet(h.ID, c.siphonBack)
	}
}
