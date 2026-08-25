package console

import "net/http"

type runDayRequest struct {
	CloudCover float64 `json:"cloud_cover"`
}

type startupRequest struct {
	FlowRate float64 `json:"flow_rate"`
}

func (s *Server) apiRunDay(w http.ResponseWriter, r *http.Request) {
	var req runDayRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	result, err := s.plant.RunDay(req.CloudCover)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, result)
}

func (s *Server) apiStartupSequence(w http.ResponseWriter, r *http.Request) {
	var req startupRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.plant.RunStartupSequence(req.FlowRate); err != nil {
		s.writeError(w, http.StatusConflict, err.Error())
		return
	}
	s.writeBody(w, map[string]string{"status": "started"})
}

func (s *Server) apiReset(w http.ResponseWriter, _ *http.Request) {
	s.plant.Reset()
	s.writeBody(w, map[string]string{"status": "reset"})
}

func (s *Server) apiConfig(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, map[string]any{
		"receiver": s.plant.Receiver.Config(),
		"salt":     s.plant.Salt.Config(),
	})
}

func (s *Server) apiAlarmList(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, map[string][]string{"latched": s.plant.Alarm.List()})
}

func (s *Server) apiAuditEvents(w http.ResponseWriter, _ *http.Request) {
	events, err := s.plant.Audit.Recent(50)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, map[string]any{"events": events})
}
