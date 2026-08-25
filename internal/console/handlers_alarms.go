package console

import "net/http"

func (s *Server) alarmsPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(alarmsHTML()))
}

func (s *Server) apiAlarms(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, "alarms")
}
