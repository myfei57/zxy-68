package console

import "net/http"

func (s *Server) apiSave(w http.ResponseWriter, _ *http.Request) {
	if err := s.plant.Save(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, map[string]string{"status": "saved"})
}

func (s *Server) apiRestore(w http.ResponseWriter, _ *http.Request) {
	if err := s.plant.Restore(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, map[string]string{"status": "restored"})
}
