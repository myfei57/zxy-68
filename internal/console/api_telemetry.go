package console

import "net/http"

func (s *Server) apiTelemetry(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, s.plant.Telemetry())
}
