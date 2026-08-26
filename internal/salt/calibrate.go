package salt

import "cspplant/internal/receiver"

func (l *Loop) CalibrationCoeff() float64 {
	return l.calibrationCoeff
}

func (l *Loop) Calibrate(recv *receiver.Receiver, coeff float64) {
	recv.SetFlowThreshold(l.calibrationCoeff * baseFlowRate)
	l.calibrationCoeff = coeff
}
