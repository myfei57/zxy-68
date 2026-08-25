package verifycase

import (
	"testing"

	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/ns"
	"cspplant/internal/store"
	"cspplant/internal/wash"
)

func TestCspMirrorWashReturnOrder(t *testing.T) {
	st := store.New(t.TempDir())
	ctrl := field.New(st, audit.New(st))
	ctrl.AddMirror("m1", ns.ZoneEast)
	cart := wash.New()
	report := cart.RunWashCycle(ctrl.Field(), ns.ZoneEast)
	if report.SiphonBack {
		t.Fatal("siphon back must not happen when the return pump stops first")
	}
	if ctrl.Field().Get("m1").Wet {
		t.Fatal("mirror drive must not get wet")
	}
}
