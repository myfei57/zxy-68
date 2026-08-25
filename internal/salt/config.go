package salt

type Config struct {
	CalibrationCoeff float64
}

func (l *Loop) Config() Config {
	return Config{CalibrationCoeff: l.calibrationCoeff}
}

func (l *Loop) Reset() {
	l.pumpRunning = false
	l.pumpLevel = 0
	l.coldRunning = false
	l.hotRunning = false
}
