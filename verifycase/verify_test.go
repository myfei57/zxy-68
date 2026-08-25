package verifycase

import (
	"testing"

	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/store"
)

func TestCspTrackAfterIrradiancePersist(t *testing.T) {
	st := store.New(t.TempDir())
	ctrl := field.New(st, audit.New(st))
	ctrl.SetIrradiance(500)
	if _, err := ctrl.TrackCycle(); err != nil {
		t.Fatal(err)
	}
	ctrl.SetIrradiance(800)
	if _, err := ctrl.TrackCycle(); err != nil {
		t.Fatal(err)
	}
	durable, err := ctrl.DurableIrradiance()
	if err != nil {
		t.Fatal(err)
	}
	if durable != 800 {
		t.Fatalf("durable irradiance = %v, want 800", durable)
	}
}
