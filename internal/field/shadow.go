package field

import "math"

func ShadowFactor(azimuth, elevation, neighborAz, neighborEl float64) float64 {
	azDiff := math.Abs(azimuth - neighborAz)
	if azDiff > 180 {
		azDiff = 360 - azDiff
	}
	if azDiff < 2 && neighborEl > elevation {
		return 1.0
	}
	return 0.0
}

func (c *Controller) BlockedRatio() float64 {
	mirrors := c.hel.All()
	if len(mirrors) < 2 {
		return 0
	}
	blocked := 0.0
	for i, m := range mirrors {
		for j, n := range mirrors {
			if i == j {
				continue
			}
			if ShadowFactor(m.Azimuth, m.Elevation, n.Azimuth, n.Elevation) > 0 {
				blocked++
				break
			}
		}
	}
	return blocked / float64(len(mirrors))
}
