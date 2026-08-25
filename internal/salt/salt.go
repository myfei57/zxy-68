package salt

const baseFlowRate = 1000.0

type Loop struct {
	pumpRunning      bool
	pumpLevel        float64
	coldRunning      bool
	hotRunning       bool
	calibrationCoeff float64
}

func New() *Loop {
	return &Loop{calibrationCoeff: 1.0}
}

func (l *Loop) PumpRunning() bool {
	return l.pumpRunning
}

func (l *Loop) PumpLevel() float64 {
	return l.pumpLevel
}

func (l *Loop) ColdRunning() bool {
	return l.coldRunning
}

func (l *Loop) HotRunning() bool {
	return l.hotRunning
}
