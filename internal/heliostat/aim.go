package heliostat

import "cspplant/internal/ns"

func (f *Field) ManualAim(zone ns.Zone, azimuth, elevation float64) int {
	applied := 0
	for _, h := range f.mirrors {
		if h.Zone != zone {
			continue
		}
		h.Manual = true
		h.ManualAz = azimuth
		h.ManualEl = elevation
		h.Azimuth = azimuth
		h.Elevation = elevation
		applied++
	}
	return applied
}

func (f *Field) ReleaseManual(zone ns.Zone) int {
	released := 0
	for _, h := range f.mirrors {
		if h.Zone != zone || !h.Manual {
			continue
		}
		h.Manual = false
		released++
	}
	return released
}
