package steam

func (l *Loop) Pressure(mainValveOpen bool) float64 {
	if mainValveOpen {
		return 9.5
	}
	if l.bypassOpen {
		return 7.0
	}
	return 11.0
}
