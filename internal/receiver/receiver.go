package receiver

type Receiver struct {
	flowRate           float64
	flowConfirmed      bool
	headerPressure     float64
	mainValveOpen      bool
	derate             float64
	flowThreshold      float64
	inletSetpoint      float64
	interlockReduction float64
	steamPressure      float64
	sensor             *Sensor
}

func New() *Receiver {
	return &Receiver{derate: 1.0, inletSetpoint: 0.0, sensor: NewSensor()}
}
