package field

import (
	"cspplant/internal/audit"
	"cspplant/internal/heliostat"
	"cspplant/internal/store"
)

type Controller struct {
	irr   *Irradiance
	hel   *heliostat.Field
	store *store.Store
	audit *audit.Recorder
}

func New(st *store.Store, rec *audit.Recorder) *Controller {
	irr := NewIrradiance(st)
	hel := heliostat.NewField(irr)
	return &Controller{irr: irr, hel: hel, store: st, audit: rec}
}

func (c *Controller) Field() *heliostat.Field {
	return c.hel
}

func (c *Controller) TrackCycle() (float64, error) {
	if err := c.irr.Persist(); err != nil {
		return 0, err
	}
	angle, err := c.hel.Track()
	if err != nil {
		return 0, err
	}
	c.audit.Record("field", "tracking cycle completed")
	return angle, nil
}
