package console

import "net/http"

func (s *Server) saltPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(saltHTML()))
}

func (s *Server) apiSalt(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, "salt")
}
