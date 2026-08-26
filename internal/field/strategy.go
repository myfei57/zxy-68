package field

type AimMode int

const (
	AimTrack AimMode = iota
	AimStow
	AimWash
)

type AimStrategy struct {
	Mode      AimMode
	Azimuth   float64
	Elevation float64
}

func (c *Controller) Strategy() AimStrategy {
	if c.hel.Count() == 0 {
		return AimStrategy{Mode: AimStow}
	}
	irr := c.irr.Read()
	return AimStrategy{
		Mode:      AimTrack,
		Azimuth:   irr * 0.05,
		Elevation: irr * 0.03,
	}
}
