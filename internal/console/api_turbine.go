package console

import "net/http"

type turbineRequest struct {
	Target float64 `json:"target"`
}

func (s *Server) apiTurbineLoad(w http.ResponseWriter, r *http.Request) {
	var req turbineRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	s.writeBody(w, map[string]float64{"actual": s.plant.TurbineLoad(req.Target)})
}
