package alarm

type Manager struct {
	latches map[string]bool
}

func New() *Manager {
	return &Manager{latches: make(map[string]bool)}
}

func (m *Manager) Raise(id string) {
	m.latches[id] = true
}

func (m *Manager) Latched(id string) bool {
	return m.latches[id]
}
