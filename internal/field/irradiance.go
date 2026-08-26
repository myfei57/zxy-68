package field

import "cspplant/internal/store"

type Irradiance struct {
	current float64
	durable float64
	store   *store.Store
}

func NewIrradiance(st *store.Store) *Irradiance {
	return &Irradiance{store: st}
}

func (i *Irradiance) Set(v float64) {
	i.current = v
}

func (i *Irradiance) Read() float64 {
	return i.current
}

func (i *Irradiance) CurrentIrradiance() float64 {
	return i.current
}

func (i *Irradiance) Persist() error {
	i.durable = i.current
	return i.store.Save("field/irradiance", i.durable)
}

func (i *Irradiance) Durable() (float64, error) {
	var v float64
	if err := i.store.Load("field/irradiance", &v); err != nil {
		return 0, err
	}
	return v, nil
}

func (i *Irradiance) DurableIrradiance() (float64, error) {
	return i.Durable()
}

func (c *Controller) SetIrradiance(v float64) {
	c.irr.Set(v)
}

func (c *Controller) CurrentIrradiance() float64 {
	return c.irr.CurrentIrradiance()
}

func (c *Controller) DurableIrradiance() (float64, error) {
	return c.irr.DurableIrradiance()
}
