package console

import "net/http"

func (s *Server) mirrorPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(mirrorHTML()))
}

func (s *Server) apiMirror(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, "mirror")
}
