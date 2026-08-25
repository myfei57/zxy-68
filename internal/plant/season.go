package plant

type SeasonResult struct {
	Days            int     `json:"days"`
	TotalEnergy     float64 `json:"total_energy"`
	PeakTemperature float64 `json:"peak_temperature"`
	AlarmDays       int     `json:"alarm_days"`
}

func (p *Plant) RunSeason(days int, cloudCover float64) (SeasonResult, error) {
	result := SeasonResult{Days: days}
	for i := 0; i < days; i++ {
		day, err := p.RunDay(cloudCover)
		if err != nil {
			return result, err
		}
		result.TotalEnergy += day.Energy
		if day.PeakTemperature > result.PeakTemperature {
			result.PeakTemperature = day.PeakTemperature
		}
		if p.Alarm.Latched("receiver-overheat") {
			result.AlarmDays++
			p.ConfirmAlarm(0)
		}
	}
	return result, nil
}
