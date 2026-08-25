package audit

type Summary struct {
	Total  int
	Actors map[string]int
}

func (r *Recorder) Summarize() (Summary, error) {
	events, err := r.List()
	if err != nil {
		return Summary{}, err
	}
	actors := make(map[string]int)
	for _, evt := range events {
		actors[evt.Actor]++
	}
	return Summary{Total: len(events), Actors: actors}, nil
}
