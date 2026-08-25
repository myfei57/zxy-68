package heliostat

func (f *Field) Track() (float64, error) {
	durable, err := f.reader.DurableIrradiance()
	if err != nil {
		return 0, err
	}
	azimuth := azimuthFor(durable)
	elevation := elevationFor(durable)
	for _, h := range f.mirrors {
		if h.Excluded || h.Manual {
			continue
		}
		h.Azimuth = azimuth
		h.Elevation = elevation
	}
	return azimuth, nil
}

func azimuthFor(irradiance float64) float64 {
	return irradiance * 0.05
}

func elevationFor(irradiance float64) float64 {
	return irradiance * 0.03
}
