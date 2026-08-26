package steam

type Loop struct {
	bypassOpen bool
}

func New() *Loop {
	return &Loop{}
}

func (l *Loop) BypassOpen() bool {
	return l.bypassOpen
}

func (l *Loop) OpenBypass() {
	l.bypassOpen = true
}

func (l *Loop) CloseBypass() {
	l.bypassOpen = false
}
