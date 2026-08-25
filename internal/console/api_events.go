package console

import "net/http"

func (s *Server) apiEvents(w http.ResponseWriter, _ *http.Request) {
	events, err := s.plant.EventLog(50)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, map[string]any{"events": events})
}
