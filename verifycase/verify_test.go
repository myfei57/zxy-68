package verifycase

import (
	"testing"

	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/ns"
	"cspplant/internal/store"
)

func TestCspHeliostatManualOverride(t *testing.T) {
	st := store.New(t.TempDir())
	ctrl := field.New(st, audit.New(st))
	ctrl.AddMirror("m1", ns.ZoneEast)
	ctrl.ManualOverride(ns.ZoneEast, 10, 20)
	ctrl.SetIrradiance(500)
	if _, err := ctrl.TrackCycle(); err != nil {
		t.Fatal(err)
	}
	h := ctrl.Field().Get("m1")
	if h.Azimuth != 10 || h.Elevation != 20 {
		t.Fatalf("manual aim overwritten: azimuth=%v elevation=%v", h.Azimuth, h.Elevation)
	}
}
