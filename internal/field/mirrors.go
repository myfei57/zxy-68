package field

import "cspplant/internal/ns"

func (c *Controller) AddMirror(id string, zone ns.Zone) bool {
	if c.hel.Get(id) != nil {
		return false
	}
	c.hel.Add(id, zone)
	c.audit.Record("field", "mirror added "+id)
	return true
}

func (c *Controller) RemoveMirror(id string) bool {
	ok := c.hel.Remove(id)
	if ok {
		c.audit.Record("field", "mirror removed "+id)
	}
	return ok
}

func (c *Controller) MirrorCount() int {
	return c.hel.Count()
}

func (c *Controller) Stow() int {
	n := c.hel.Stow()
	c.audit.Record("field", "field stowed")
	return n
}
