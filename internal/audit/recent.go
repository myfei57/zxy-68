package audit

func (r *Recorder) Recent(limit int) ([]Event, error) {
	events, err := r.List()
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > len(events) {
		limit = len(events)
	}
	return events[len(events)-limit:], nil
}
