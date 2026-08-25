package heliostat

func (f *Field) Remove(id string) bool {
	if _, ok := f.mirrors[id]; !ok {
		return false
	}
	delete(f.mirrors, id)
	return true
}

func (f *Field) Count() int {
	return len(f.mirrors)
}

func (f *Field) Stow() int {
	applied := 0
	for _, h := range f.mirrors {
		h.Azimuth = 0
		h.Elevation = 0
		applied++
	}
	return applied
}

func (f *Field) Restore(mirrors []*Heliostat) {
	f.mirrors = make(map[string]*Heliostat, len(mirrors))
	for _, h := range mirrors {
		f.mirrors[h.ID] = h
	}
}
