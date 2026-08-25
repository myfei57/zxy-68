package salt

func HeaderPressure(coldRunning, hotRunning bool) float64 {
	pressure := 2.0
	if coldRunning {
		pressure += 0.5
	}
	if hotRunning {
		pressure += 0.5
	}
	return pressure
}

func (l *Loop) ExpectedHeaderPressure() float64 {
	return HeaderPressure(l.coldRunning, l.hotRunning)
}
