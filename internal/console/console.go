package console

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"cspplant/internal/plant"
)

type Server struct {
	plant *plant.Plant
}

func New(p *plant.Plant) *Server {
	return &Server{plant: p}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.rootIndex)
	r.Get("/api", s.apiIndex)
	r.Get("/api/zones", s.apiZones)
	r.Get("/healthz", s.healthz)
	r.Get("/mirror", s.mirrorPage)
	r.Get("/receiver", s.receiverPage)
	r.Get("/salt", s.saltPage)
	r.Get("/alarms", s.alarmsPage)
	r.Get("/api/mirror", s.apiMirror)
	r.Get("/api/receiver", s.apiReceiver)
	r.Get("/api/salt", s.apiSalt)
	r.Get("/api/alarms", s.apiAlarms)
	r.Get("/api/audit", s.apiAudit)
	r.Get("/api/keys", s.apiKeys)
	r.Get("/api/mirrors", s.apiMirrors)
	r.Post("/api/mirrors", s.apiAddMirror)
	r.Delete("/api/mirrors/{id}", s.apiRemoveMirror)
	r.Post("/api/mirrors/stow", s.apiStow)
	r.Get("/api/plant/config", s.apiConfig)
	r.Post("/api/plant/reset", s.apiReset)
	r.Post("/api/plant/runday", s.apiRunDay)
	r.Post("/api/plant/startup-sequence", s.apiStartupSequence)
	r.Get("/api/alarms/list", s.apiAlarmList)
	r.Get("/api/audit/events", s.apiAuditEvents)
	r.Get("/api/telemetry", s.apiTelemetry)
	r.Get("/api/status", s.apiStatus)
	r.Post("/api/plant/save", s.apiSave)
	r.Post("/api/plant/restore", s.apiRestore)
	r.Post("/api/plant/season", s.apiSeason)
	r.Post("/api/plant/anomalies", s.apiAnomalies)
	r.Post("/api/receiver/ramp", s.apiRampLoad)
	r.Post("/api/receiver/interlock", s.apiSetInterlock)
	r.Get("/api/receiver/header", s.apiHeaderStatus)
	r.Get("/api/mirror/schedule", s.apiAimSchedule)
	r.Get("/api/plant/report", s.apiReport)
	r.Get("/api/events", s.apiEvents)
	r.Post("/api/plant/forecast", s.apiForecast)
	r.Post("/api/steam/turbine", s.apiTurbineLoad)
	r.Post("/api/mirror/track", s.apiTrack)
	r.Post("/api/receiver/startup", s.apiStartup)
	r.Post("/api/receiver/loadshed", s.apiLoadShed)
	r.Post("/api/receiver/dispatch", s.apiDispatch)
	r.Post("/api/salt/switch", s.apiSwitchTanks)
	r.Post("/api/alarms/confirm", s.apiConfirmAlarm)
	r.Post("/api/emergency", s.apiEmergencyStop)
	r.Post("/api/mirror/manual", s.apiManualOverride)
	r.Post("/api/mirror/sweep", s.apiSweep)
	r.Post("/api/wash", s.apiWash)
	return r
}

func (s *Server) Run(addr string) error {
	return http.ListenAndServe(addr, s.Router())
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) writeJSON(w http.ResponseWriter, key string) {
	snapshot := s.plant.Snapshot()
	value := snapshot[key]
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (s *Server) decode(r *http.Request, out any) error {
	return json.NewDecoder(r.Body).Decode(out)
}
