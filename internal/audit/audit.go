package audit

import (
	"sort"
	"time"

	"github.com/google/uuid"

	"cspplant/internal/store"
)

type Event struct {
	ID     string    `json:"id"`
	Time   time.Time `json:"time"`
	Actor  string    `json:"actor"`
	Detail string    `json:"detail"`
}

type Recorder struct {
	store *store.Store
}

func New(st *store.Store) *Recorder {
	return &Recorder{store: st}
}

func (r *Recorder) Record(actor, detail string) (string, error) {
	evt := Event{
		ID:     uuid.NewString(),
		Time:   time.Now().UTC(),
		Actor:  actor,
		Detail: detail,
	}
	if err := r.store.Save("audit/"+evt.ID, evt); err != nil {
		return "", err
	}
	return evt.ID, nil
}

func (r *Recorder) List() ([]Event, error) {
	entries, err := r.store.ListDir("audit")
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(entries))
	for _, key := range entries {
		var evt Event
		if err := r.store.Load(key, &evt); err != nil {
			continue
		}
		events = append(events, evt)
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Time.Before(events[j].Time) })
	return events, nil
}
