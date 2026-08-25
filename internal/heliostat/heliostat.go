package heliostat

import "cspplant/internal/ns"

type Heliostat struct {
	ID        string
	Zone      ns.Zone
	Azimuth   float64
	Elevation float64
	Manual    bool
	ManualAz  float64
	ManualEl  float64
	DriveOn   bool
	Excluded  bool
	Wet       bool
}

type IrradianceReader interface {
	CurrentIrradiance() float64
	DurableIrradiance() (float64, error)
}

type Field struct {
	mirrors map[string]*Heliostat
	reader  IrradianceReader
}

func NewField(reader IrradianceReader) *Field {
	return &Field{mirrors: make(map[string]*Heliostat), reader: reader}
}

func (f *Field) Add(id string, zone ns.Zone) *Heliostat {
	h := &Heliostat{ID: id, Zone: zone}
	f.mirrors[id] = h
	return h
}

func (f *Field) Get(id string) *Heliostat {
	return f.mirrors[id]
}

func (f *Field) InZone(zone ns.Zone) []*Heliostat {
	out := make([]*Heliostat, 0)
	for _, h := range f.mirrors {
		if h.Zone == zone {
			out = append(out, h)
		}
	}
	return out
}

func (f *Field) All() []*Heliostat {
	out := make([]*Heliostat, 0, len(f.mirrors))
	for _, h := range f.mirrors {
		out = append(out, h)
	}
	return out
}
