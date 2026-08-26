package verifycase

import (
	"testing"

	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/ns"
	"cspplant/internal/store"
)

func TestCspFieldSafeZoneFresh(t *testing.T) {
	st := store.New(t.TempDir())
	ctrl := field.New(st, audit.New(st))
	ctrl.AddMirror("m1", ns.ZoneWest)
	ctrl.MarkMaintenance("m1", true)
	ctrl.Sweep(ns.ZoneWest, 90, 45)
	if ctrl.Field().Get("m1").Azimuth != 0 {
		t.Fatalf("excluded mirror moved during sweep: azimuth=%v", ctrl.Field().Get("m1").Azimuth)
	}
}
