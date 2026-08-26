package console

import "net/http"

type rampRequest struct {
	Target float64 `json:"target"`
}

type interlockRequest struct {
	Reduction float64 `json:"reduction"`
}

func (s *Server) apiRampLoad(w http.ResponseWriter, r *http.Request) {
	var req rampRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	setpoint := s.plant.RampLoad(req.Target)
	s.writeBody(w, map[string]float64{"inlet_setpoint": setpoint})
}

func (s *Server) apiSetInterlock(w http.ResponseWriter, r *http.Request) {
	var req interlockRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	s.plant.SetInterlockReduction(req.Reduction)
	s.writeBody(w, map[string]float64{"reduction": s.plant.Receiver.InterlockReduction()})
}

func (s *Server) apiHeaderStatus(w http.ResponseWriter, _ *http.Request) {
	s.writeBody(w, s.plant.HeaderStatus())
}

func (s *Server) apiAimSchedule(w http.ResponseWriter, _ *http.Request) {
	cloudCover := 0.0
	s.writeBody(w, s.plant.Field.AimSchedule(cloudCover))
}
