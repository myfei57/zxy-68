package console

import "net/http"

func (s *Server) receiverPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(receiverHTML()))
}

func (s *Server) apiReceiver(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, "receiver")
}
