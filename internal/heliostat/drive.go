package heliostat

func (f *Field) MarkWet(id string, wet bool) bool {
	h := f.mirrors[id]
	if h == nil {
		return false
	}
	h.Wet = wet
	return true
}
