package console

import "net/http"

type forecastRequest struct {
	DayOfYear  int     `json:"day_of_year"`
	CloudCover float64 `json:"cloud_cover"`
}

func (s *Server) apiForecast(w http.ResponseWriter, r *http.Request) {
	var req forecastRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DayOfYear < 1 || req.DayOfYear > 365 {
		s.writeError(w, http.StatusBadRequest, "day_of_year must be between 1 and 365")
		return
	}
	s.writeBody(w, s.plant.Forecast(req.DayOfYear, req.CloudCover))
}
