package console

import (
	"encoding/json"
	"net/http"

	"cspplant/internal/ns"
)

type trackRequest struct {
	Hour       float64 `json:"hour"`
	CloudCover float64 `json:"cloud_cover"`
}

type dispatchRequest struct {
	Setpoint float64 `json:"setpoint"`
}

type confirmRequest struct {
	Celsius float64 `json:"celsius"`
}

type zoneRequest struct {
	Zone      string  `json:"zone"`
	Azimuth   float64 `json:"azimuth"`
	Elevation float64 `json:"elevation"`
}

func (s *Server) apiTrack(w http.ResponseWriter, r *http.Request) {
	var req trackRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	report, err := s.plant.DailyCycle(req.Hour, req.CloudCover)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, report)
}

func (s *Server) apiStartup(w http.ResponseWriter, _ *http.Request) {
	if err := s.plant.Startup(); err != nil {
		s.writeError(w, http.StatusConflict, err.Error())
		return
	}
	s.writeBody(w, map[string]string{"status": "started"})
}

func (s *Server) apiLoadShed(w http.ResponseWriter, _ *http.Request) {
	s.plant.LoadShed()
	s.writeBody(w, map[string]string{"status": "load_shed"})
}

func (s *Server) apiDispatch(w http.ResponseWriter, r *http.Request) {
	var req dispatchRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	setpoint := s.plant.Dispatch(req.Setpoint)
	s.writeBody(w, map[string]float64{"inlet_setpoint": setpoint})
}

func (s *Server) apiSwitchTanks(w http.ResponseWriter, _ *http.Request) {
	s.plant.SwitchTanks()
	s.writeBody(w, map[string]string{"status": "switched"})
}

func (s *Server) apiConfirmAlarm(w http.ResponseWriter, r *http.Request) {
	var req confirmRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	s.plant.ConfirmAlarm(req.Celsius)
	s.writeBody(w, map[string]string{"status": "confirmed"})
}

func (s *Server) apiEmergencyStop(w http.ResponseWriter, _ *http.Request) {
	if err := s.plant.EmergencyStop(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, map[string]string{"status": "stopped"})
}

func (s *Server) apiManualOverride(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	applied := s.plant.ManualOverride(ns.Zone(req.Zone), req.Azimuth, req.Elevation)
	s.writeBody(w, map[string]int{"applied": applied})
}

func (s *Server) apiSweep(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	applied := s.plant.Sweep(ns.Zone(req.Zone), req.Azimuth, req.Elevation)
	s.writeBody(w, map[string]int{"applied": applied})
}

func (s *Server) apiWash(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := s.decode(r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	report := s.plant.WashCycle(ns.Zone(req.Zone))
	s.writeBody(w, report)
}

func (s *Server) apiAudit(w http.ResponseWriter, _ *http.Request) {
	summary, err := s.plant.Audit.Summarize()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeBody(w, summary)
}

func (s *Server) apiKeys(w http.ResponseWriter, _ *http.Request) {
	keys, err := s.plant.Store.ListAll()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	count, _ := s.plant.Store.Count()
	bytes, _ := s.plant.Store.TotalBytes()
	s.writeBody(w, map[string]any{
		"keys":        keys,
		"count":       count,
		"total_bytes": bytes,
	})
}

func (s *Server) writeBody(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}
