package console

import "net/http"

var endpointIndex = []string{
	"/healthz",
	"/mirror",
	"/receiver",
	"/salt",
	"/alarms",
	"/api/mirror",
	"/api/receiver",
	"/api/salt",
	"/api/alarms",
	"/api/telemetry",
	"/api/mirrors",
	"/api/events",
	"/api/plant/report",
}

func (s *Server) apiIndex(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, map[string]any{
		"service":   "cspplant",
		"endpoints": endpointIndex,
	})
}

func (s *Server) rootIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	s.writeBody(w, map[string]any{
		"service": "cspplant",
		"health":  "/healthz",
	})
}
