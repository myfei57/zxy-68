package alarm

import "sort"

func (m *Manager) List() []string {
	out := make([]string, 0, len(m.latches))
	for id, latched := range m.latches {
		if latched {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func (m *Manager) ClearAll() int {
	cleared := 0
	for id, latched := range m.latches {
		if latched {
			m.latches[id] = false
			cleared++
		}
	}
	return cleared
}
