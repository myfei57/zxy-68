package alarm

type Severity int

const (
	SeverityClear Severity = iota
	SeverityWarning
	SeverityCritical
)

func (m *Manager) Severity(id string) Severity {
	if m.Latched(id) {
		return SeverityCritical
	}
	return SeverityClear
}

func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "warning"
	case SeverityCritical:
		return "critical"
	default:
		return "clear"
	}
}
