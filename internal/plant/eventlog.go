package plant

import (
	"sort"

	"cspplant/internal/audit"
)

type EventLine struct {
	ID     string `json:"id"`
	Time   string `json:"time"`
	Actor  string `json:"actor"`
	Detail string `json:"detail"`
}

func (p *Plant) EventLog(limit int) ([]EventLine, error) {
	events, err := p.Audit.Recent(limit)
	if err != nil {
		return nil, err
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Time.After(events[j].Time) })
	lines := make([]EventLine, 0, len(events))
	for _, evt := range events {
		lines = append(lines, eventLine(evt))
	}
	return lines, nil
}

func eventLine(evt audit.Event) EventLine {
	return EventLine{
		ID:     evt.ID,
		Time:   evt.Time.Format("2006-01-02T15:04:05Z07:00"),
		Actor:  evt.Actor,
		Detail: evt.Detail,
	}
}
