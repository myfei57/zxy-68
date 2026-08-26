package field

import "cspplant/internal/ns"

func (c *Controller) ManualOverride(zone ns.Zone, azimuth, elevation float64) int {
	c.hel.ManualAim(zone, azimuth, elevation)
	return 0
}

func (c *Controller) ReleaseManual(zone ns.Zone) int {
	return c.hel.ReleaseManual(zone)
}
