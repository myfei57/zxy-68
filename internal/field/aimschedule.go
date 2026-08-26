package field

type AimScheduleEntry struct {
	Hour      float64 `json:"hour"`
	Azimuth   float64 `json:"azimuth"`
	Elevation float64 `json:"elevation"`
}

func (c *Controller) AimSchedule(cloudCover float64) []AimScheduleEntry {
	entries := make([]AimScheduleEntry, 0, 15)
	for hour := 6.0; hour <= 20.0; hour++ {
		irradiance := ClearSkyIrradiance(hour, cloudCover)
		entries = append(entries, AimScheduleEntry{
			Hour:      hour,
			Azimuth:   irradiance * 0.05,
			Elevation: irradiance * 0.03,
		})
	}
	return entries
}
