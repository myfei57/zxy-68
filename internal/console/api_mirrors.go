package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"cspplant/internal/ns"
)

type mirrorRequest struct {
	ID   string `json:"id"`
	Zone string `json:"zone"`
}

func (s *Server) apiMirrors(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, s.plant.Mirrors())
}

func (s *Server) apiAddMirror(w http.ResponseWriter, r *http.Request) {
	var req mirrorRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	zone := ns.Zone(req.Zone)
	if !zone.Valid() {
		s.writeError(w, http.StatusBadRequest, "invalid zone")
		return
	}
	if !s.plant.AddMirror(req.ID, zone) {
		s.writeError(w, http.StatusConflict, "mirror already exists")
		return
	}
	s.writeBody(w, map[string]bool{"created": true})
}

func (s *Server) apiRemoveMirror(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.plant.RemoveMirror(id) {
		s.writeError(w, http.StatusNotFound, "mirror not found")
		return
	}
	s.writeBody(w, map[string]bool{"removed": true})
}

func (s *Server) apiStow(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, map[string]int{"stowed": s.plant.Stow()})
}
