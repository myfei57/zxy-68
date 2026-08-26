package field

import "cspplant/internal/ns"

func (c *Controller) Sweep(zone ns.Zone, azimuth, elevation float64) int {
	return c.hel.Sweep(zone, azimuth, elevation)
}

func (c *Controller) MarkMaintenance(id string, excluded bool) bool {
	c.hel.SetExcluded(id, excluded)
	return true
}
