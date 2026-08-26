package console

import "net/http"

func (s *Server) apiStatus(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, map[string]any{
		"status":      s.plant.Status(),
		"description": s.plant.Describe(),
	})
}
