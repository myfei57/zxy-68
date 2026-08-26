package ns

func AllZones() []Zone {
	return []Zone{ZoneEast, ZoneWest, ZoneNorth, ZoneSouth}
}

func (z Zone) Label() string {
	switch z {
	case ZoneEast:
		return "东区"
	case ZoneWest:
		return "西区"
	case ZoneNorth:
		return "北区"
	case ZoneSouth:
		return "南区"
	default:
		return "未知"
	}
}
