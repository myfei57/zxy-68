package ns

type Zone string

const (
	ZoneEast  Zone = "east"
	ZoneWest  Zone = "west"
	ZoneNorth Zone = "north"
	ZoneSouth Zone = "south"
)

func (z Zone) Key() string {
	return string(z)
}

func (z Zone) Valid() bool {
	switch z {
	case ZoneEast, ZoneWest, ZoneNorth, ZoneSouth:
		return true
	default:
		return false
	}
}

type State string

const (
	StateIdle    State = "idle"
	StateRunning State = "running"
	StateStopped State = "stopped"
	StateDerated State = "derated"
	StateFault   State = "fault"
)

func (s State) String() string {
	return string(s)
}

type ValvePosition int

const (
	ValveClosed ValvePosition = 0
	ValveOpen   ValvePosition = 100
)
