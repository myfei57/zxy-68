package wash

type Cart struct {
	returnPumpRunning bool
	tankLevel         float64
	siphonBack        bool
}

func New() *Cart {
	return &Cart{tankLevel: 100, returnPumpRunning: true}
}

func (c *Cart) SiphonBack() bool {
	return c.siphonBack
}
