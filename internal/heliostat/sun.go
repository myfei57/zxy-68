package heliostat

import "math"

type SunPosition struct {
	Azimuth   float64
	Elevation float64
}

func SunPositionAt(hour float64) SunPosition {
	angle := (hour - 6.0) / 12.0 * math.Pi
	elevation := math.Sin(angle) * 45.0
	if elevation < 0 {
		elevation = 0
	}
	azimuth := 90.0 + hour*10.0
	return SunPosition{Azimuth: azimuth, Elevation: elevation}
}
