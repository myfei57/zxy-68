package heliostat

import "cspplant/internal/ns"

func (f *Field) SetExcluded(id string, excluded bool) bool {
	h := f.mirrors[id]
	if h == nil {
		return false
	}
	h.Excluded = excluded
	return true
}

func (f *Field) Sweep(zone ns.Zone, azimuth, elevation float64) int {
	applied := 0
	for _, h := range f.mirrors {
		if h.Zone != zone || h.Excluded {
			continue
		}
		h.Azimuth = azimuth
		h.Elevation = elevation
		applied++
	}
	return applied
}
