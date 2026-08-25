package console

import "net/http"

func (s *Server) apiReport(w http.ResponseWriter, _ *http.Request) {
	telemetry := s.plant.Telemetry()
	anomalies := s.plant.DetectAnomalies(3.5)
	limits := s.plant.Receiver.Config()
	s.writeBody(w, map[string]any{
		"telemetry": telemetry,
		"anomalies": anomalies,
		"receiver":  limits,
	})
}
