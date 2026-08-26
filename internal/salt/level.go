package salt

type TankLevels struct {
	Cold float64
	Hot  float64
}

func (l *Loop) TankLevels() TankLevels {
	return TankLevels{
		Cold: coldLevel(l.coldRunning),
		Hot:  hotLevel(l.hotRunning),
	}
}

func coldLevel(running bool) float64 {
	if running {
		return 0.35
	}
	return 0.65
}

func hotLevel(running bool) float64 {
	if running {
		return 0.7
	}
	return 0.4
}
