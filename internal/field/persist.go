package field

import (
	"errors"

	"cspplant/internal/heliostat"
	"cspplant/internal/store"
)

func (c *Controller) SaveMirrors() error {
	return c.store.Save("field/mirrors", c.hel.All())
}

func (c *Controller) LoadMirrors() error {
	var mirrors []*heliostat.Heliostat
	err := c.store.Load("field/mirrors", &mirrors)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	c.hel.Restore(mirrors)
	return nil
}
