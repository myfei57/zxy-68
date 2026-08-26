package wash

import (
	"cspplant/internal/heliostat"
	"cspplant/internal/ns"
)

type CycleReport struct {
	ZonesCleaned int
	SiphonBack   bool
}

func (c *Cart) RunWashCycle(hel *heliostat.Field, zone ns.Zone) CycleReport {
	c.Shutdown(hel, zone)
	return CycleReport{
		ZonesCleaned: len(hel.InZone(zone)),
		SiphonBack:   c.SiphonBack(),
	}
}
