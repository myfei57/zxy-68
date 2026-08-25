package receiver

type Sensor struct {
	value float64
}

func NewSensor() *Sensor {
	return &Sensor{}
}

func (s *Sensor) Read() float64 {
	return s.value
}

func (s *Sensor) Set(v float64) {
	s.value = v
}

func (r *Receiver) Temperature() float64 {
	return r.sensor.Read()
}

func (r *Receiver) SetTemperature(v float64) {
	r.sensor.Set(v)
}
