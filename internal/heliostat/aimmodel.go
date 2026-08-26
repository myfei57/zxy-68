package heliostat

import "math"

func AimNormal(sun SunPosition) (tilt, azimuth float64) {
	tilt = 45.0 + sun.Elevation*0.5
	azimuth = sun.Azimuth
	return tilt, azimuth
}

func (f *Field) TrackSunWithTilt(pos SunPosition) int {
	tilt, azimuth := AimNormal(pos)
	applied := 0
	for _, h := range f.mirrors {
		if h.Excluded || h.Manual {
			continue
		}
		h.Elevation = tilt
		h.Azimuth = azimuth
		applied++
	}
	return applied
}

func AngleDiff(a, b float64) float64 {
	diff := math.Abs(a - b)
	if diff > 180 {
		diff = 360 - diff
	}
	return diff
}
