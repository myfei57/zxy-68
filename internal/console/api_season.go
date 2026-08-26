package console

import "net/http"

type seasonRequest struct {
	Days       int     `json:"days"`
	CloudCover float64 `json:"cloud_cover"`
}

type anomalyRequest struct {
	HeaderLimit float64 `json:"header_limit"`
}

func (s *Server) apiSeason(w http.ResponseWriter, r *http.Request) {
	var req seasonRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Days <= 0 || req.Days > 365 {
		s.writeError(w, http.StatusBadRequest, "days must be between 1 and 365")
		return
	}
	result, err := s.plant.RunSeason(req.Days, req.CloudCover)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, result)
}

func (s *Server) apiAnomalies(w http.ResponseWriter, r *http.Request) {
	var req anomalyRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	s.writeBody(w, map[string][]string{"anomalies": s.plant.DetectAnomalies(req.HeaderLimit)})
}
